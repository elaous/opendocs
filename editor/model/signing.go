// signing.go implements task #98's "web-standard signing path" half of
// Digital signatures: a real cryptographic signature over a document's
// own content (ECDSA P-256/SHA-256, Go's standard crypto/ecdsa --
// portable, pure-Go-compatible code that compiles identically for a
// native unit test and for GOOS=js GOARCH=wasm, with no browser
// SubtleCrypto interop needed at all), not a drawn/typed signature
// widget inserted into the document (that's closer to a form field,
// task #95's own scope, and isn't what this task's ROADMAP entry
// describes). "Regional signature systems" -- the ROADMAP entry's own
// second half -- are deliberately not attempted here: that entry's own
// text already scopes them to the plugin API (task #71) instead of the
// core app, since those vary too much by jurisdiction to bake in.
//
// A Signature is deliberately per-document, not per-block or anchored
// to a text range -- signing is an act over the *whole document's*
// content at a point in time, the same "one flat slice, not a shadow
// index" posture Comments/Tags already take for their own document-
// level state. Multiple people can each sign the same document (a
// real multi-party contract's own shape); Document.Signatures is a
// slice for exactly that reason.
package model

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
)

// Signature is one signing event over a document's own content at the
// moment SignDocument ran. PublicKey (base64 DER, x509.MarshalPKIXPublicKey)
// travels with the signature itself, not just the private signer's own
// browser -- so anyone who opens the document, not only the original
// signer, can call VerifySignature and check it, the same "self-
// contained, no external key server needed" posture a real detached
// signature takes. ContentHash (hex SHA-256) is stored for display (a
// human-checkable fingerprint) even though VerifySignature itself
// always recomputes a fresh hash from the document's current content
// rather than trusting this stored copy -- see VerifySignature's own
// doc comment for why that's what actually detects tampering.
type Signature struct {
	SignerName     string `json:"signerName"`
	SignedAt       string `json:"signedAt"` // RFC3339
	PublicKey      string `json:"publicKey"`
	SignatureValue string `json:"signature"`
	ContentHash    string `json:"contentHash"`
}

// GenerateSigningKey creates a fresh P-256 ECDSA keypair -- the
// browser side (editor/signing.go) generates one once per browser and
// persists it in LocalStorage, the same "one identity per browser"
// footing a signing key needs (there's no user-account-backed key
// custody here, task #141's own OIDC identity is a separate concern:
// SignerName below is free text, optionally defaulted from a signed-in
// user's own display name, but the actual cryptographic key is local
// to this browser regardless of sign-in state).
func GenerateSigningKey() (*ecdsa.PrivateKey, error) {
	return ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
}

// EncodeSigningKey/DecodeSigningKey round-trip a private key as plain
// base64 (x509's own PKCS8 DER encoding underneath) -- LocalStorage
// only holds strings, and PKCS8 is the standard, algorithm-agnostic
// container Go's own x509 package already provides marshal/unmarshal
// for, rather than a hand-rolled encoding.
func EncodeSigningKey(priv *ecdsa.PrivateKey) (string, error) {
	der, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(der), nil
}

func DecodeSigningKey(s string) (*ecdsa.PrivateKey, error) {
	der, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParsePKCS8PrivateKey(der)
	if err != nil {
		return nil, err
	}
	priv, ok := key.(*ecdsa.PrivateKey)
	if !ok {
		return nil, errors.New("signing: stored key is not an ECDSA private key")
	}
	return priv, nil
}

// encodePublicKey/decodePublicKey are EncodeSigningKey/DecodeSigningKey's
// public-key counterparts (x509.MarshalPKIXPublicKey, the standard
// container for a bare public key) -- this half travels inside
// Signature.PublicKey, embedded in the document itself, not kept
// private to one browser's own LocalStorage the way the signing key
// is.
func encodePublicKey(pub *ecdsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(der), nil
}

func decodePublicKey(s string) (*ecdsa.PublicKey, error) {
	der, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, err
	}
	key, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, err
	}
	pub, ok := key.(*ecdsa.PublicKey)
	if !ok {
		return nil, errors.New("signing: embedded public key is not an ECDSA public key")
	}
	return pub, nil
}

// signableContent produces the exact bytes SignDocument hashes and
// VerifySignature re-hashes: a serializedDocument (document.go's own
// marshalDocument shape) with its own Signatures field cleared first,
// so a document's own accumulated signatures never feed back into what
// each one covers -- the same reasoning excluding a checksum field
// from its own checksum always needs. Deliberately the *entire* rest
// of a document's own saved content (text, formatting, every other
// per-document setting), not just the visible text -- the same
// "signing the document" scope a real signed PDF/contract has, not
// "signing this paragraph."
func signableContent(d *Document) ([]byte, error) {
	s, err := MarshalDocument(d)
	if err != nil {
		return nil, err
	}
	var sd serializedDocument
	if err := json.Unmarshal([]byte(s), &sd); err != nil {
		return nil, err
	}
	sd.Signatures = nil
	return json.Marshal(sd)
}

// HashDocumentContent returns the hex SHA-256 of d's own signable
// content -- exported for the panel's own "fingerprint" display
// (signing.go, editor package) without exposing signableContent's own
// serializedDocument-shaped intermediate.
func HashDocumentContent(d *Document) (string, error) {
	b, err := signableContent(d)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// SignDocument signs d's current content with priv, appending the
// resulting Signature to d.Signatures and returning it. signerName is
// free text (the panel's own prompt, defaulted from a signed-in user's
// display name when there is one) -- not verified against priv in any
// way, the same "a name is just a label, the key is what's actually
// checked" split a real signed PDF's own visible signer name and
// underlying certificate already have.
func SignDocument(d *Document, priv *ecdsa.PrivateKey, signerName string, signedAt string) (Signature, error) {
	hash, err := HashDocumentContent(d)
	if err != nil {
		return Signature{}, err
	}
	hashBytes, err := hex.DecodeString(hash)
	if err != nil {
		return Signature{}, err
	}
	sigBytes, err := ecdsa.SignASN1(rand.Reader, priv, hashBytes)
	if err != nil {
		return Signature{}, err
	}
	pubStr, err := encodePublicKey(&priv.PublicKey)
	if err != nil {
		return Signature{}, err
	}
	sig := Signature{
		SignerName:     signerName,
		SignedAt:       signedAt,
		PublicKey:      pubStr,
		SignatureValue: base64.StdEncoding.EncodeToString(sigBytes),
		ContentHash:    hash,
	}
	d.Signatures = append(d.Signatures, sig)
	return sig, nil
}

// VerifySignature reports whether sig is a valid signature over d's
// *current* content -- always re-hashing the live document rather than
// trusting sig.ContentHash, so any edit made after signing (even one
// that somehow reproduced the same stored hash string, which
// ecdsa.VerifyASN1 alone already makes practically impossible) is
// caught by the cryptographic check itself, not a separate string
// comparison. A malformed embedded public key or signature value
// reports (false, nil) -- not a caller-visible error, since "this
// signature doesn't verify" and "this signature is corrupt" both mean
// the same thing to a user: don't trust it.
func VerifySignature(d *Document, sig Signature) (bool, error) {
	hash, err := HashDocumentContent(d)
	if err != nil {
		return false, err
	}
	hashBytes, err := hex.DecodeString(hash)
	if err != nil {
		return false, err
	}
	pub, err := decodePublicKey(sig.PublicKey)
	if err != nil {
		return false, nil
	}
	sigBytes, err := base64.StdEncoding.DecodeString(sig.SignatureValue)
	if err != nil {
		return false, nil
	}
	return ecdsa.VerifyASN1(pub, hashBytes, sigBytes), nil
}

// RemoveSignature deletes the signature at index -- a mis-signed
// document (the wrong key, a typo'd signer name caught immediately
// after) needs some way back out, the same "reject rather than leave
// something wrong in place forever" posture most of this app's own
// delete actions already take. Reports whether it actually removed
// one.
func RemoveSignature(d *Document, index int) bool {
	if index < 0 || index >= len(d.Signatures) {
		return false
	}
	d.Signatures = append(d.Signatures[:index], d.Signatures[index+1:]...)
	return true
}
