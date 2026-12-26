package application

// Rigel: the device key ring pins Rigel's and Sipeed's keys, because system
// firmware comes from Sipeed only and is verified against it. Application
// packages replace Rigel itself, so by default only the keys in
// rigel-update-keys.json may sign them. The marker file also accepts
// Sipeed-signed application packages.

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"

	"NanoKVM-Server/proto"
	authservice "NanoKVM-Server/service/auth"
	"NanoKVM-Server/updateverify"
)

const rigelUpdateKeyRingName = "rigel-update-keys.json"

var (
	rigelTrustSipeedFlagPath = "/etc/kvm/rigel_trust_sipeed_updates"
	sipeedTrustKeyRingPath   = updateKeyRingPath
)

// applicationKeyRing returns the keys that may sign an application package.
func applicationKeyRing(
	load func(string) (updateverify.KeyRing, error),
	keyRingPath string,
) (updateverify.KeyRing, error) {
	all, err := load(keyRingPath)
	if err != nil {
		return nil, err
	}
	if sipeedTrusted() {
		return all, nil
	}
	rigelPath := filepath.Join(filepath.Dir(keyRingPath), rigelUpdateKeyRingName)
	if _, err := os.Lstat(rigelPath); errors.Is(err, os.ErrNotExist) {
		return all, nil
	}
	rigel, err := load(rigelPath)
	if err != nil {
		return nil, err
	}
	// No Rigel key committed yet: nothing could be installed otherwise.
	if len(rigel) == 0 {
		return all, nil
	}
	log.Infof("application packages need a Rigel signature; %s also accepts Sipeed's", rigelTrustSipeedFlagPath)
	return rigel, nil
}

func sipeedTrusted() bool {
	_, err := os.Stat(rigelTrustSipeedFlagPath)
	return err == nil
}

// GetSipeedTrust reports whether Sipeed-signed application packages are
// accepted too. There is nothing to choose without a Rigel key.
func (s *Service) GetSipeedTrust(c *gin.Context) {
	var rsp proto.Response
	rigel, err := updateverify.LoadKeyRing(
		filepath.Join(filepath.Dir(sipeedTrustKeyRingPath), rigelUpdateKeyRingName),
	)
	rsp.OkRspWithData(c, &proto.GetSipeedTrustRsp{
		Enabled:   sipeedTrusted(),
		Available: err == nil && len(rigel) > 0,
	})
}

// SetSipeedTrust changes which keys are trusted, so it needs the same
// re-authentication as turning signature verification off.
func (s *Service) SetSipeedTrust(c *gin.Context) {
	var req proto.SetSipeedTrustReq
	var rsp proto.Response

	if err := proto.ParseFormRequest(c, &req); err != nil || req.Enabled == nil {
		rsp.ErrRsp(c, -1, "invalid arguments")
		return
	}
	if err := verifyUpdateSignatureChallenge(
		c,
		strings.TrimSpace(req.Challenge),
		authservice.SensitiveActionUpdateSignatureVerification,
	); err != nil {
		log.Warnf("failed to authorize Sipeed update trust change: %s", err)
		rsp.ErrRsp(c, -3, "sensitive action verification required")
		return
	}
	if err := setSipeedTrusted(*req.Enabled); err != nil {
		if errors.Is(err, errApplicationUpdateBusy) {
			rsp.ErrRsp(c, -2, "application update is busy")
			return
		}
		log.Errorf("failed to persist Sipeed update trust: %s", err)
		rsp.ErrRsp(c, -4, "set Sipeed update trust failed")
		return
	}

	log.Warnf("Sipeed-signed application updates accepted: %t", *req.Enabled)
	rsp.OkRspWithData(c, &proto.GetSipeedTrustRsp{Enabled: *req.Enabled, Available: true})
}

func setSipeedTrusted(trusted bool) error {
	// Same lock as the signature-verification setting: never change trust
	// under a running update.
	lock, err := openAndLockApplicationFile(applicationUpdatePolicyLockPath, true)
	if err != nil {
		return err
	}
	defer unlockApplicationFile(lock)

	busy, err := applicationUpdatePolicyUnitBusy()
	if err != nil {
		return err
	}
	if busy {
		return errApplicationUpdateBusy
	}

	if !trusted {
		err := os.Remove(rigelTrustSipeedFlagPath)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err := os.MkdirAll(filepath.Dir(rigelTrustSipeedFlagPath), 0o755); err != nil {
		return err
	}
	return os.WriteFile(rigelTrustSipeedFlagPath, nil, 0o600)
}
