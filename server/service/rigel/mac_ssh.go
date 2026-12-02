package rigel

import (
	"context"
	"crypto/ed25519"
	"errors"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/ssh"
)

// Connexion SSH réelle vers le Mac (golang.org/x/crypto/ssh, déjà dans
// go.mod du serveur). Port 22 de Session à distance de macOS.

// tamponLimite : garde les sortieMacMax premiers octets, compte le reste.
type tamponLimite struct {
	b     []byte
	coupe bool
}

func (t *tamponLimite) Write(p []byte) (int, error) {
	if reste := sortieMacMax + 1 - len(t.b); reste > 0 {
		if len(p) > reste {
			t.b = append(t.b, p[:reste]...)
			t.coupe = true
		} else {
			t.b = append(t.b, p...)
		}
	} else {
		t.coupe = true
	}
	return len(p), nil
}

func executerSSH(ctx context.Context, adresse, utilisateur string, cle ed25519.PrivateKey,
	empreinteConnue string, commande string, delai time.Duration) ([]byte, int, string, error) {
	signataire, err := ssh.NewSignerFromKey(cle)
	if err != nil {
		return nil, 0, "", err
	}
	vue := ""
	cfg := &ssh.ClientConfig{
		User: utilisateur,
		Auth: []ssh.AuthMethod{ssh.PublicKeys(signataire)},
		HostKeyCallback: func(_ string, _ net.Addr, k ssh.PublicKey) error {
			vue = ssh.FingerprintSHA256(k)
			if empreinteConnue != "" && vue != empreinteConnue {
				return fmt.Errorf("the Mac's host key changed (%s, expected %s)", vue, empreinteConnue)
			}
			return nil
		},
		// 5 s pour se connecter : le Mac est au bout du câble.
		Timeout: 5 * time.Second,
	}
	ctx, annuler := context.WithTimeout(ctx, delai)
	defer annuler()
	cible := net.JoinHostPort(adresse, "22")
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", cible)
	if err != nil {
		return nil, 0, "", fmt.Errorf("cannot reach the Mac (is Remote Login on?): %w", err)
	}
	c, chans, reqs, err := ssh.NewClientConn(conn, cible, cfg)
	if err != nil {
		_ = conn.Close()
		return nil, 0, vue, fmt.Errorf("SSH login refused (was the key added on the Mac?): %w", err)
	}
	client := ssh.NewClient(c, chans, reqs)
	defer client.Close()
	go func() {
		<-ctx.Done()
		_ = client.Close()
	}()
	session, err := client.NewSession()
	if err != nil {
		return nil, 0, vue, err
	}
	defer session.Close()
	var sortie tamponLimite
	session.Stdout = &sortie
	session.Stderr = &sortie
	err = session.Run(commande)
	code := 0
	if err != nil {
		var sortieErr *ssh.ExitError
		if errors.As(err, &sortieErr) {
			code = sortieErr.ExitStatus()
		} else if ctx.Err() != nil {
			return sortie.b, -1, vue, fmt.Errorf("command timed out after %s", delai)
		} else {
			return sortie.b, -1, vue, err
		}
	}
	return sortie.b, code, vue, nil
}
