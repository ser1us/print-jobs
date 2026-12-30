package feature_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/tests"
)

var withAddress = laraveltest.Env(map[string]string{"APP_URL": "https://prints.test"})

// device answers challenges like a phone with one passkey.
type device struct {
	key    *ecdsa.PrivateKey
	id     []byte
	user   string
	origin string
	flags  byte
}

func newDevice(t *testing.T) *device {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}

	// The person is present and has unlocked the device.
	return &device{key: key, id: []byte("0123456789abcdef"), origin: "https://prints.test", flags: 0x05}
}

type passkeyOptions struct {
	PublicKey struct {
		Challenge string `json:"challenge"`
		User      struct {
			ID string `json:"id"`
		} `json:"user"`
	} `json:"publicKey"`
}

func optionsFrom(t *testing.T, client *laraveltest.Client, path string) passkeyOptions {
	t.Helper()
	return client.PostJSON(path, nil).AssertOK().JSON[passkeyOptions]()
}

func encode(data []byte) string { return base64.RawURLEncoding.EncodeToString(data) }

func (d *device) clientData(kind, challenge string) []byte {
	return fmt.Appendf(nil, `{"type":%q,"challenge":%q,"origin":%q,"crossOrigin":false}`, kind, challenge, d.origin)
}

func (d *device) authenticatorData(flags byte) []byte {
	host := sha256.Sum256([]byte("prints.test"))

	return append(append(host[:], flags), 0, 0, 0, 0)
}

func (d *device) create(t *testing.T, options passkeyOptions) string {
	t.Helper()
	d.user = options.PublicKey.User.ID
	point, err := d.key.PublicKey.Bytes()
	if err != nil {
		t.Fatal(err)
	}

	data := append(d.authenticatorData(d.flags|0x40), make([]byte, 16)...)
	data = binary.BigEndian.AppendUint16(data, uint16(len(d.id)))
	data = append(data, d.id...)
	data = append(data, 0xa5, 0x01, 0x02, 0x03, 0x26, 0x20, 0x01, 0x21, 0x58, 0x20)
	data = append(data, point[1:33]...)
	data = append(data, 0x22, 0x58, 0x20)
	data = append(data, point[33:]...)

	attestation := []byte("\xa3\x63fmt\x64none\x67attStmt\xa0\x68authData\x58")
	attestation = append(append(attestation, byte(len(data))), data...)

	return d.answer(t, map[string]any{
		"clientDataJSON":    encode(d.clientData("webauthn.create", options.PublicKey.Challenge)),
		"attestationObject": encode(attestation),
	})
}

func (d *device) get(t *testing.T, options passkeyOptions) string {
	t.Helper()
	clientData, data := d.clientData("webauthn.get", options.PublicKey.Challenge), d.authenticatorData(d.flags)
	hash := sha256.Sum256(clientData)
	digest := sha256.Sum256(append(data[:len(data):len(data)], hash[:]...))
	signature, err := ecdsa.SignASN1(rand.Reader, d.key, digest[:])
	if err != nil {
		t.Fatal(err)
	}

	return d.answer(t, map[string]any{
		"clientDataJSON":    encode(clientData),
		"authenticatorData": encode(data),
		"signature":         encode(signature),
		"userHandle":        d.user,
	})
}

func (d *device) answer(t *testing.T, response map[string]any) string {
	t.Helper()
	answer, err := json.Marshal(map[string]any{
		"id": encode(d.id), "rawId": encode(d.id), "type": "public-key", "response": response, "clientExtensionResults": map[string]any{},
	})
	if err != nil {
		t.Fatal(err)
	}

	return string(answer)
}

func addPasskey(t *testing.T, client *laraveltest.Client, phone *device) *webtest.Response {
	t.Helper()
	answer := phone.create(t, optionsFrom(t, client, "/account/passkeys/options"))

	return client.Post("/account/passkeys", url.Values{"name": {"Pixel"}, "credential": {answer}})
}

func TestLoggingInWithAPasskey(t *testing.T) {
	client := tests.New(t, withAddress)
	fakeSpoolman(client)
	user, phone := client.Create(factories.User), newDevice(t)
	addPasskey(t, client.ActingAs(&user), phone).AssertValid()
	client.AssertDatabaseHas("passkeys", db.Values{"user_id": user.ID, "name": "Pixel", "last_used_at": nil})

	guest := client.NewBrowser()
	guest.Get("/").AssertRedirect("/login")
	answer := phone.get(t, optionsFrom(t, guest, "/passkey-login/options"))
	guest.Post("/passkey-login", url.Values{"credential": {answer}}).AssertValid().AssertRedirect("/")
	guest.Get("/account").AssertOK().AssertProp("auth.user.email", user.Email).AssertProp("passkeys.0.name", "Pixel")
	client.AssertDatabaseMissing("passkeys", db.Values{"last_used_at": nil})

	client.NewBrowser().Post("/passkey-login", url.Values{"credential": {answer}}).AssertInvalid("passkey")
}

func TestPasskeysThatDontMatchAreRefused(t *testing.T) {
	client := tests.New(t, withAddress)
	user, phone := client.Create(factories.User), newDevice(t)
	addPasskey(t, client.ActingAs(&user), phone).AssertValid()

	stranger, elsewhere, locked := *newDevice(t), *phone, *phone
	stranger.user = phone.user
	elsewhere.origin = "https://evil.test"
	locked.flags = 0x01
	for name, wrong := range map[string]device{"another key": stranger, "another site": elsewhere, "not unlocked": locked} {
		guest := client.NewBrowser()
		answer := wrong.get(t, optionsFrom(t, guest, "/passkey-login/options"))
		guest.Post("/passkey-login", url.Values{"credential": {answer}}).AssertInvalid("passkey")
		guest.Get("/account").AssertRedirect("/login")
		t.Log("refused:", name)
	}
}

func TestPeopleOnlyChangeTheirOwnPasskeys(t *testing.T) {
	client := tests.New(t, withAddress)
	user, other, phone := client.Create(factories.User), client.Create(factories.User), newDevice(t)
	addPasskey(t, client.ActingAs(&user), phone).AssertValid()

	client.ActingAs(&other).Delete("/account/passkeys/1").AssertNotFound()
	client.ActingAs(&other).Put("/account/passkeys/1", url.Values{"name": {"Mine"}}).AssertNotFound()
	client.ActingAs(&user).Put("/account/passkeys/1", url.Values{"name": {""}}).AssertInvalid("name")
	client.ActingAs(&user).Put("/account/passkeys/1", url.Values{"name": {"Password manager"}}).AssertValid()
	client.ActingAs(&user).Get("/account").AssertProp("passkeys.0.name", "Password manager")
	client.AssertDatabaseCount("passkeys", 1)
	client.ActingAs(&user).Delete("/account/passkeys/1")
	client.AssertDatabaseCount("passkeys", 0)

	guest := client.NewBrowser()
	answer := phone.get(t, optionsFrom(t, guest, "/passkey-login/options"))
	guest.Post("/passkey-login", url.Values{"credential": {answer}}).AssertInvalid("passkey")
}
