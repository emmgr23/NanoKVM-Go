package application

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"

	"NanoKVM-Server/proto"
	authservice "NanoKVM-Server/service/auth"
	"NanoKVM-Server/updateverify"
)

// throwawayKey exists only for the duration of one test run.
func throwawayKey(t *testing.T) ed25519.PublicKey {
	t.Helper()
	publicKey, _, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return publicKey
}

func writeTestKeyRing(t *testing.T, path string, publicKeys ...ed25519.PublicKey) {
	t.Helper()
	file := updateverify.KeyRingFile{Schema: 1, Keys: []updateverify.Key{}}
	for _, publicKey := range publicKeys {
		file.Keys = append(file.Keys, updateverify.Key{
			KeyID:     updateverify.PublicKeyID(publicKey),
			Algorithm: "ed25519",
			PublicKey: base64.StdEncoding.EncodeToString(publicKey),
		})
	}
	data, err := json.Marshal(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func useRigelTrustFlag(t *testing.T, path string) {
	t.Helper()
	original := rigelTrustSipeedFlagPath
	rigelTrustSipeedFlagPath = path
	t.Cleanup(func() { rigelTrustSipeedFlagPath = original })
}

func TestApplicationKeyRing(t *testing.T) {
	sipeed, rigel := throwawayKey(t), throwawayKey(t)

	for _, test := range []struct {
		name      string
		rigelRing func(t *testing.T, path string)
		trust     bool
		want      []ed25519.PublicKey
		wantError bool
	}{
		{
			name:      "Rigel keys only by default",
			rigelRing: func(t *testing.T, path string) { writeTestKeyRing(t, path, rigel) },
			want:      []ed25519.PublicKey{rigel},
		},
		{
			name:      "marker also trusts Sipeed",
			rigelRing: func(t *testing.T, path string) { writeTestKeyRing(t, path, rigel) },
			trust:     true,
			want:      []ed25519.PublicKey{sipeed, rigel},
		},
		{
			name:      "no Rigel key committed yet",
			rigelRing: func(t *testing.T, path string) { writeTestKeyRing(t, path) },
			want:      []ed25519.PublicKey{sipeed, rigel},
		},
		{
			name:      "package without a Rigel ring",
			rigelRing: func(*testing.T, string) {},
			want:      []ed25519.PublicKey{sipeed, rigel},
		},
		{
			name: "damaged Rigel ring fails closed",
			rigelRing: func(t *testing.T, path string) {
				if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
					t.Fatal(err)
				}
			},
			wantError: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			directory := t.TempDir()
			keyRingPath := filepath.Join(directory, "update-keys.json")
			writeTestKeyRing(t, keyRingPath, sipeed, rigel)
			test.rigelRing(t, filepath.Join(directory, rigelUpdateKeyRingName))

			flag := filepath.Join(directory, "trust-sipeed")
			if test.trust {
				if err := os.WriteFile(flag, nil, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			useRigelTrustFlag(t, flag)

			keys, err := applicationKeyRing(updateverify.LoadKeyRing, keyRingPath)
			if test.wantError {
				if err == nil {
					t.Fatalf("got %d keys, want an error", len(keys))
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if len(keys) != len(test.want) {
				t.Fatalf("got %d keys, want %d", len(keys), len(test.want))
			}
			for _, publicKey := range test.want {
				if _, ok := keys[updateverify.PublicKeyID(publicKey)]; !ok {
					t.Fatalf("key %s is missing", updateverify.PublicKeyID(publicKey))
				}
			}
		})
	}
}

func TestApplicationKeyRingKeepsMissingRingAnError(t *testing.T) {
	useRigelTrustFlag(t, filepath.Join(t.TempDir(), "trust-sipeed"))
	_, err := applicationKeyRing(updateverify.LoadKeyRing, filepath.Join(t.TempDir(), "update-keys.json"))
	if err == nil {
		t.Fatal("missing key ring accepted")
	}
}

func withSipeedTrustState(t *testing.T) (keyRingPath, flag string) {
	t.Helper()
	// Lock file and marker live in a scratch directory; the update unit is idle.
	withUpdateSignatureVerificationTestState(t)
	directory := t.TempDir()
	keyRingPath = filepath.Join(directory, "update-keys.json")
	flag = filepath.Join(directory, "kvm", "trust-sipeed")
	useRigelTrustFlag(t, flag)
	original := sipeedTrustKeyRingPath
	sipeedTrustKeyRingPath = keyRingPath
	t.Cleanup(func() { sipeedTrustKeyRingPath = original })
	return keyRingPath, flag
}

func sipeedTrustRequest(t *testing.T, method, body string) (testApplicationResponse, proto.GetSipeedTrustRsp) {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(method, "/api/application/sipeed-trust", bytes.NewBufferString(body))
	request.Header.Set("Content-Type", "application/json")
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Request = request
	if method == http.MethodPost {
		NewService().SetSipeedTrust(ctx)
	} else {
		NewService().GetSipeedTrust(ctx)
	}

	var response testApplicationResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode response: %v body=%s", err, recorder.Body.String())
	}
	var data proto.GetSipeedTrustRsp
	if response.Code == 0 {
		if err := json.Unmarshal(response.Data, &data); err != nil {
			t.Fatal(err)
		}
	}
	return response, data
}

func TestSipeedTrustIsOfferedOnlyWithARigelKey(t *testing.T) {
	keyRingPath, _ := withSipeedTrustState(t)
	rigelPath := filepath.Join(filepath.Dir(keyRingPath), rigelUpdateKeyRingName)

	_, data := sipeedTrustRequest(t, http.MethodGet, "")
	if data.Available || data.Enabled {
		t.Fatalf("without a ring: %+v", data)
	}
	writeTestKeyRing(t, rigelPath)
	if _, data = sipeedTrustRequest(t, http.MethodGet, ""); data.Available {
		t.Fatalf("with an empty ring: %+v", data)
	}
	writeTestKeyRing(t, rigelPath, throwawayKey(t))
	if _, data = sipeedTrustRequest(t, http.MethodGet, ""); !data.Available || data.Enabled {
		t.Fatalf("with a Rigel key: %+v", data)
	}
}

func TestSetSipeedTrustNeedsReauthentication(t *testing.T) {
	_, flag := withSipeedTrustState(t)
	var action string
	verifyUpdateSignatureChallenge = func(_ *gin.Context, challenge, got string) error {
		action = got
		if challenge != "valid" {
			return errors.New("invalid challenge")
		}
		return nil
	}

	response, _ := sipeedTrustRequest(t, http.MethodPost, `{"enabled":true,"challenge":"wrong"}`)
	if response.Code != -3 {
		t.Fatalf("code = %d, want -3", response.Code)
	}
	if _, err := os.Lstat(flag); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("marker written without re-authentication: %v", err)
	}
	if action != authservice.SensitiveActionUpdateSignatureVerification {
		t.Fatalf("action = %q", action)
	}

	response, data := sipeedTrustRequest(t, http.MethodPost, `{"enabled":true,"challenge":"valid"}`)
	if response.Code != 0 || !data.Enabled {
		t.Fatalf("enable: code=%d data=%+v", response.Code, data)
	}
	if info, err := os.Lstat(flag); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("marker: %v %v", info, err)
	}

	response, data = sipeedTrustRequest(t, http.MethodPost, `{"enabled":false,"challenge":"valid"}`)
	if response.Code != 0 || data.Enabled {
		t.Fatalf("disable: code=%d data=%+v", response.Code, data)
	}
	if _, err := os.Lstat(flag); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("marker left behind: %v", err)
	}
}

func TestSetSipeedTrustRefusesWhileAnUpdateRuns(t *testing.T) {
	_, flag := withSipeedTrustState(t)
	verifyUpdateSignatureChallenge = func(*gin.Context, string, string) error { return nil }
	applicationUpdatePolicyUnitBusy = func() (bool, error) { return true, nil }

	response, _ := sipeedTrustRequest(t, http.MethodPost, `{"enabled":true,"challenge":"valid"}`)
	if response.Code != -2 {
		t.Fatalf("code = %d, want -2", response.Code)
	}
	if _, err := os.Lstat(flag); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("marker written while busy: %v", err)
	}
}
