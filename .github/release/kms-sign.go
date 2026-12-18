// Copyright 2026 Anthropic PBC
// SPDX-License-Identifier: Apache-2.0

// Signs with the release signing key in Cloud KMS, in the OpenPGP format:
//
//	kms-sign.go check                         only reads the key
//	kms-sign.go sign <public key> <artifact>  prints the artifact's binary signature
//	kms-sign.go export <name> <email>         prints the newest key's armored public key
package main

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"time"

	"github.com/ProtonMail/go-crypto/openpgp"
	"github.com/ProtonMail/go-crypto/openpgp/armor"
	"github.com/ProtonMail/go-crypto/openpgp/packet"
)

func main() {
	log.SetFlags(0)
	versions := keyVersions(signIn())
	config := &packet.Config{DefaultHash: crypto.SHA512, NonDeterministicSignaturesViaNotation: new(bool)}

	switch os.Args[1] {
	case "sign":
		key := must(openpgp.ReadArmoredKeyRing(must(os.Open(os.Args[2]))))[0]
		for _, version := range versions {
			if version.public.Equal(key.PrimaryKey.PublicKey) {
				key.PrivateKey = &packet.PrivateKey{PublicKey: *key.PrimaryKey, PrivateKey: version}
				check(openpgp.DetachSign(os.Stdout, key, must(os.Open(os.Args[3])), config))
				return
			}
		}
		log.Fatal("Cloud KMS has no enabled key for this public key")
	case "export":
		version := versions[len(versions)-1]
		public := packet.NewRSAPublicKey(time.Now(), version.public)
		key := openpgp.Entity{
			PrimaryKey: public,
			PrivateKey: &packet.PrivateKey{PublicKey: *public, PrivateKey: version},
			Identities: map[string]*openpgp.Identity{},
		}
		check(key.AddUserId(os.Args[2], "", os.Args[3], config))
		out := must(armor.Encode(os.Stdout, openpgp.PublicKeyType, nil))
		check(key.Serialize(out))
		check(out.Close())
		fmt.Println()
	}
}

// keyVersion signs SHA-512 digests.
type keyVersion struct {
	token, name string
	public      *rsa.PublicKey
}

func (v keyVersion) Public() crypto.PublicKey { return v.public }

func (v keyVersion) Sign(_ io.Reader, digest []byte, _ crypto.SignerOpts) ([]byte, error) {
	var answer struct{ Signature []byte }
	kms(v.token, v.name+":asymmetricSign", map[string]any{"digest": map[string][]byte{"sha512": digest}}, &answer)
	return answer.Signature, nil
}

// keyVersions lists the enabled versions of the key ring's keys.
func keyVersions(token string) (enabled []keyVersion) {
	var ring struct{ CryptoKeys []struct{ Name string } }
	kms(token, os.Getenv("RELEASE_SIGNING_KMS_KEY_RING")+"/cryptoKeys", nil, &ring)
	for _, key := range ring.CryptoKeys {
		var versions struct {
			CryptoKeyVersions []struct{ Name, State string }
		}
		kms(token, key.Name+"/cryptoKeyVersions", nil, &versions)
		for _, version := range versions.CryptoKeyVersions {
			if version.State == "ENABLED" {
				var answer struct{ Pem string }
				kms(token, version.Name+"/publicKey", nil, &answer)
				block, _ := pem.Decode([]byte(answer.Pem))
				public := must(x509.ParsePKIXPublicKey(block.Bytes)).(*rsa.PublicKey)
				enabled = append(enabled, keyVersion{token, version.Name, public})
			}
		}
	}
	return enabled
}

func kms(token, path string, body, answer any) {
	request(token, "https://cloudkms.googleapis.com/v1/"+path, body, answer)
}

// signIn exchanges the job's GitHub token for a Google one.
func signIn() string {
	provider := "//iam.googleapis.com/" + os.Getenv("RELEASE_SIGNING_WIF_PROVIDER")
	github := os.Getenv("ACTIONS_ID_TOKEN_REQUEST_URL") + "&audience=" + url.QueryEscape("https:"+provider)
	var identity struct{ Value string }
	request(os.Getenv("ACTIONS_ID_TOKEN_REQUEST_TOKEN"), github, nil, &identity)

	var access struct {
		Token string `json:"access_token"`
	}
	request("", "https://sts.googleapis.com/v1/token", map[string]string{
		"audience":           provider,
		"grantType":          "urn:ietf:params:oauth:grant-type:token-exchange",
		"requestedTokenType": "urn:ietf:params:oauth:token-type:access_token",
		"scope":              "https://www.googleapis.com/auth/cloud-platform",
		"subjectToken":       identity.Value,
		"subjectTokenType":   "urn:ietf:params:oauth:token-type:jwt",
	}, &access)
	return access.Token
}

// request logs no address and no error body, because they can name the key and this log is public.
func request(token, address string, body, answer any) {
	method, data := http.MethodGet, []byte(nil)
	if body != nil {
		method, data = http.MethodPost, must(json.Marshal(body))
	}
	client := http.Client{Timeout: 30 * time.Second}
	for try := 1; ; try++ {
		r := must(http.NewRequest(method, address, bytes.NewReader(data)))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("User-Agent", "kms-sign/1")
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		response, err := client.Do(r)
		if err == nil && response.StatusCode == http.StatusOK {
			check(json.NewDecoder(response.Body).Decode(answer))
			return
		}
		if err == nil {
			err = fmt.Errorf("%s answered %s", r.URL.Host, response.Status)
		} else {
			err = fmt.Errorf("%s: %w", r.URL.Host, errors.Unwrap(err))
		}
		if try == 4 || response != nil && response.StatusCode < 500 {
			log.Fatal(err)
		}
		time.Sleep(5 * time.Second)
	}
}

func must[T any](value T, err error) T {
	check(err)
	return value
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
