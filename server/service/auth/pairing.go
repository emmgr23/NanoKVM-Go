package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"NanoKVM-Server/proto"
	"NanoKVM-Server/service/rigel"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

// Appairage par QR code (F7, T5 ; choix d'Emm le 30/11 : le scan remplace le
// mot de passe, pas la double authentification).
//
// L'écran Rigel tire un code à usage unique quand la page « KVM Remote »
// s'ouvre et l'écrit dans FichierAppairage (« CODE EXPIRATION_UNIX »). Le voir
// sur l'écran du boîtier prouve qu'on est devant. KVM Remote le renvoie ici :
// le code est effacé au premier essai réussi ; un code faux compte comme un
// mot de passe faux (même limitation des essais par adresse).

var (
	FichierAppairage  = "/run/rigel/appairage"
	FichierEmpreinte  = "/run/rigel/empreinte"
	CertificatServeur = "/etc/kvm/server.crt"
	maintenant        = time.Now
)

// 10 caractères de l'alphabet de Crockford sans 0, O, 1, I, L (31 signes) :
// 31^10, environ 2^49 ; avec 2 minutes de validité et la limitation des
// essais, impossible à deviner.
const longueurCodeAppairage = 10

type pairReq struct {
	Code string `json:"code" form:"code"`
}

var errCodeAppairage = errors.New("pairing code invalid or expired")

// lireCodeAppairage : le code en cours et son expiration.
func lireCodeAppairage(chemin string) (string, time.Time, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return "", time.Time{}, err
	}
	champs := strings.Fields(string(b))
	if len(champs) != 2 || len(champs[0]) != longueurCodeAppairage {
		return "", time.Time{}, errCodeAppairage
	}
	exp, err := strconv.ParseInt(champs[1], 10, 64)
	if err != nil {
		return "", time.Time{}, errCodeAppairage
	}
	return champs[0], time.Unix(exp, 0), nil
}

// consommerCodeAppairage vérifie le code (comparaison à temps constant) et
// l'efface s'il est bon : un code ne sert qu'une fois.
func consommerCodeAppairage(chemin, propose string) error {
	code, exp, err := lireCodeAppairage(chemin)
	if err != nil {
		return errCodeAppairage
	}
	if maintenant().After(exp) {
		_ = os.Remove(chemin)
		return errCodeAppairage
	}
	propose = strings.ToUpper(strings.TrimSpace(propose))
	if len(propose) != len(code) || subtle.ConstantTimeCompare([]byte(propose), []byte(code)) != 1 {
		return errCodeAppairage
	}
	if err := os.Remove(chemin); err != nil {
		return errCodeAppairage
	}
	return nil
}

// Pair : POST /api/auth/pair {code}. Sans double authentification : le jeton
// de session, comme une connexion. Avec : un défi, que l'app termine par
// /api/auth/login {challenge, code} (le même chemin qu'après un mot de passe).
func (s *Service) Pair(c *gin.Context) {
	var req pairReq
	var rsp proto.Response
	conf := getConfig()
	ip := c.ClientIP()
	if conf.Authentication == "disable" {
		rsp.OkRspWithData(c, &proto.LoginRsp{Token: "disabled"})
		return
	}

	account, err := GetAccount()
	if err != nil || account == nil {
		time.Sleep(tokenFailureDelay)
		rsp.ErrRsp(c, -3, "get account failed")
		return
	}
	username := strings.TrimSpace(account.Username)
	if until, limited := loginRateLimitedUntil(username, ip); limited {
		auditAuthEvent("auth_login_rate_limited", authAuditFields(c, username, "pair", "rate_limited"))
		writeAuthRateLimitRsp(c, &rsp, until)
		return
	}
	if err := c.ShouldBind(&req); err != nil || req.Code == "" || len(req.Code) > 32 {
		time.Sleep(invalidParameterDelay)
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	if err := consommerCodeAppairage(FichierAppairage, req.Code); err != nil {
		recordLoginFailure(username, ip)
		auditAuthEvent("auth_login_failed", authAuditFields(c, username, "pair", "code_invalid"))
		time.Sleep(invalidCredentialDelay)
		rsp.ErrRsp(c, -2, "invalid or expired pairing code")
		return
	}

	enabled, err := isTOTPEnabled()
	if err != nil {
		time.Sleep(tokenFailureDelay)
		rsp.ErrRsp(c, -3, "read two factor state failed")
		return
	}
	if enabled {
		challenge, err := createLoginChallenge(username, ip, c.Request.UserAgent())
		if err != nil {
			time.Sleep(tokenFailureDelay)
			rsp.ErrRsp(c, -3, "generate challenge failed")
			return
		}
		auditAuthEvent("auth_pair_2fa_required", authAuditFields(c, username, "pair", ""))
		rsp.OkRspWithData(c, &proto.LoginRsp{Requires2FA: true, Challenge: challenge})
		return
	}
	if s.issueLoginToken(c, username, conf, &rsp) {
		clearLoginFailures(username, ip)
		auditAuthEvent("auth_pair_success", authAuditFields(c, username, "pair", ""))
		log.Infof("paired a device by QR code")
	}
}

// EmpreinteCertificat : SHA-256 du certificat HTTPS (DER), en hexadécimal ;
// c'est ce que KVM Remote compare avant d'envoyer le code.
func EmpreinteCertificat(chemin string) (string, error) {
	b, err := os.ReadFile(chemin)
	if err != nil {
		return "", err
	}
	bloc, _ := pem.Decode(b)
	if bloc == nil || bloc.Type != "CERTIFICATE" {
		return "", errors.New("no certificate in " + chemin)
	}
	somme := sha256.Sum256(bloc.Bytes)
	return hex.EncodeToString(somme[:]), nil
}

// EcrireEmpreinte : au démarrage du serveur, pour que l'écran la mette dans le
// QR code (il ne sait pas lire un certificat). Sans HTTPS, rien n'est écrit.
func EcrireEmpreinte() {
	fp, err := EmpreinteCertificat(CertificatServeur)
	if err != nil {
		_ = os.Remove(FichierEmpreinte)
		return
	}
	if err := os.MkdirAll(filepath.Dir(FichierEmpreinte), 0o700); err != nil {
		return
	}
	if err := os.WriteFile(FichierEmpreinte, []byte(fp+"\n"), 0o600); err != nil {
		log.Warnf("cannot write certificate fingerprint: %v", err)
	}
}

type deviceLoginReq struct {
	ID  string `json:"id" form:"id"`
	Key string `json:"key" form:"key"`
}

// DeviceLogin : POST /api/auth/device {id, key}, sans jeton. Un appareil associé
// (service/rigel/registre.go) échange sa clé contre un jeton neuf. Pas de code
// 2FA ici : la clé n'a été remise qu'après une association complète (code du
// QR et, si elle est active, double authentification). Une clé fausse compte
// comme un mot de passe faux (même limitation des essais).
func (s *Service) DeviceLogin(c *gin.Context) {
	var req deviceLoginReq
	var rsp proto.Response
	conf := getConfig()
	ip := c.ClientIP()
	if conf.Authentication == "disable" {
		rsp.OkRspWithData(c, &proto.LoginRsp{Token: "disabled"})
		return
	}
	account, err := GetAccount()
	if err != nil || account == nil {
		time.Sleep(tokenFailureDelay)
		rsp.ErrRsp(c, -3, "get account failed")
		return
	}
	username := strings.TrimSpace(account.Username)
	if until, limited := loginRateLimitedUntil(username, ip); limited {
		auditAuthEvent("auth_login_rate_limited", authAuditFields(c, username, "device", "rate_limited"))
		writeAuthRateLimitRsp(c, &rsp, until)
		return
	}
	// 64 caractères au plus : id de 16, clé de 43 en base64.
	if err := c.ShouldBind(&req); err != nil || req.ID == "" || req.Key == "" || len(req.ID) > 64 || len(req.Key) > 64 {
		time.Sleep(invalidParameterDelay)
		rsp.ErrRsp(c, -1, "invalid parameters")
		return
	}
	if _, ok := rigel.RegistreParDefaut.Verifier(req.ID, req.Key); !ok {
		recordLoginFailure(username, ip)
		auditAuthEvent("auth_login_failed", authAuditFields(c, username, "device", "device_key_invalid"))
		time.Sleep(invalidCredentialDelay)
		rsp.ErrRsp(c, -2, "unknown device or invalid key")
		return
	}
	if s.issueLoginToken(c, username, conf, &rsp) {
		clearLoginFailures(username, ip)
		auditAuthEvent("auth_device_success", authAuditFields(c, username, "device", ""))
	}
}
