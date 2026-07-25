package model

import "testing"

func TestSigningKeyEncodeDecodeRoundTrip(t *testing.T) {
	priv, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey: %v", err)
	}
	encoded, err := EncodeSigningKey(priv)
	if err != nil {
		t.Fatalf("EncodeSigningKey: %v", err)
	}
	if encoded == "" {
		t.Fatalf("EncodeSigningKey returned an empty string")
	}
	decoded, err := DecodeSigningKey(encoded)
	if err != nil {
		t.Fatalf("DecodeSigningKey: %v", err)
	}
	if !priv.Equal(decoded) {
		t.Fatalf("decoded key does not equal the original")
	}
}

func TestDecodeSigningKeyRejectsGarbage(t *testing.T) {
	if _, err := DecodeSigningKey("not valid base64!!"); err == nil {
		t.Fatalf("DecodeSigningKey should reject non-base64 input")
	}
	if _, err := DecodeSigningKey("aGVsbG8gd29ybGQ="); err == nil {
		t.Fatalf("DecodeSigningKey should reject base64 that isn't a PKCS8 key")
	}
}

func TestSignDocumentAndVerifySignature(t *testing.T) {
	d := newTestDoc("hello world")
	priv, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey: %v", err)
	}

	sig, err := SignDocument(d, priv, "Alice", "2026-07-24T12:00:00Z")
	if err != nil {
		t.Fatalf("SignDocument: %v", err)
	}
	if sig.SignerName != "Alice" {
		t.Fatalf("sig.SignerName = %q, want %q", sig.SignerName, "Alice")
	}
	if sig.SignatureValue == "" || sig.PublicKey == "" || sig.ContentHash == "" {
		t.Fatalf("sig has an empty field it shouldn't: %+v", sig)
	}
	if len(d.Signatures) != 1 || d.Signatures[0].SignatureValue != sig.SignatureValue {
		t.Fatalf("SignDocument should append the signature to d.Signatures, got %+v", d.Signatures)
	}

	ok, err := VerifySignature(d, sig)
	if err != nil {
		t.Fatalf("VerifySignature: %v", err)
	}
	if !ok {
		t.Fatalf("VerifySignature should report true for an unmodified, correctly signed document")
	}
}

func TestVerifySignatureDetectsTampering(t *testing.T) {
	d := newTestDoc("hello world")
	priv, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey: %v", err)
	}
	sig, err := SignDocument(d, priv, "Alice", "2026-07-24T12:00:00Z")
	if err != nil {
		t.Fatalf("SignDocument: %v", err)
	}

	// Edit the document after signing -- the signature should no
	// longer verify against the now-different content.
	d.Cursor, d.Anchor = d.Len(), d.Len()
	d.Insert(" -- tampered")

	ok, err := VerifySignature(d, sig)
	if err != nil {
		t.Fatalf("VerifySignature: %v", err)
	}
	if ok {
		t.Fatalf("VerifySignature should report false once the document changed after signing")
	}
}

func TestVerifySignatureRejectsAWrongKey(t *testing.T) {
	d := newTestDoc("hello world")
	priv1, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey: %v", err)
	}
	priv2, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey: %v", err)
	}

	sig, err := SignDocument(d, priv1, "Alice", "2026-07-24T12:00:00Z")
	if err != nil {
		t.Fatalf("SignDocument: %v", err)
	}
	// Swap in a different signer's own public key -- the signature
	// bytes were produced by priv1, so verifying against priv2's own
	// public key must fail.
	pub2, err := encodePublicKey(&priv2.PublicKey)
	if err != nil {
		t.Fatalf("encodePublicKey: %v", err)
	}
	sig.PublicKey = pub2

	ok, err := VerifySignature(d, sig)
	if err != nil {
		t.Fatalf("VerifySignature: %v", err)
	}
	if ok {
		t.Fatalf("VerifySignature should reject a signature checked against the wrong public key")
	}
}

func TestVerifySignatureRejectsMalformedFieldsWithoutError(t *testing.T) {
	d := newTestDoc("hello world")
	priv, err := GenerateSigningKey()
	if err != nil {
		t.Fatalf("GenerateSigningKey: %v", err)
	}
	sig, err := SignDocument(d, priv, "Alice", "2026-07-24T12:00:00Z")
	if err != nil {
		t.Fatalf("SignDocument: %v", err)
	}

	bad := sig
	bad.PublicKey = "not a real key"
	if ok, err := VerifySignature(d, bad); ok || err != nil {
		t.Fatalf("VerifySignature(malformed public key) = (%v, %v), want (false, nil)", ok, err)
	}

	bad2 := sig
	bad2.SignatureValue = "not a real signature"
	if ok, err := VerifySignature(d, bad2); ok || err != nil {
		t.Fatalf("VerifySignature(malformed signature value) = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestSignDocumentTwiceAllowsMultipleSigners(t *testing.T) {
	d := newTestDoc("a contract")
	priv1, _ := GenerateSigningKey()
	priv2, _ := GenerateSigningKey()

	sig1, err := SignDocument(d, priv1, "Alice", "2026-07-24T12:00:00Z")
	if err != nil {
		t.Fatalf("SignDocument (Alice): %v", err)
	}
	sig2, err := SignDocument(d, priv2, "Bob", "2026-07-24T13:00:00Z")
	if err != nil {
		t.Fatalf("SignDocument (Bob): %v", err)
	}

	if len(d.Signatures) != 2 {
		t.Fatalf("len(d.Signatures) = %d, want 2 after two independent signers", len(d.Signatures))
	}
	for _, sig := range []Signature{sig1, sig2} {
		ok, err := VerifySignature(d, sig)
		if err != nil {
			t.Fatalf("VerifySignature: %v", err)
		}
		if !ok {
			t.Fatalf("VerifySignature should report true for both %s's own signature", sig.SignerName)
		}
	}
}

func TestRemoveSignature(t *testing.T) {
	d := newTestDoc("hello world")
	priv, _ := GenerateSigningKey()
	_, _ = SignDocument(d, priv, "Alice", "2026-07-24T12:00:00Z")
	_, _ = SignDocument(d, priv, "Bob", "2026-07-24T13:00:00Z")

	if !RemoveSignature(d, 0) {
		t.Fatalf("RemoveSignature(0) should succeed")
	}
	if len(d.Signatures) != 1 || d.Signatures[0].SignerName != "Bob" {
		t.Fatalf("RemoveSignature(0) should remove Alice's signature, leaving Bob's, got %+v", d.Signatures)
	}
	if RemoveSignature(d, -1) || RemoveSignature(d, 5) {
		t.Fatalf("RemoveSignature should reject an out-of-range index")
	}
}

func TestHashDocumentContentIsStableAndChangesWithContent(t *testing.T) {
	d := newTestDoc("hello world")
	h1, err := HashDocumentContent(d)
	if err != nil {
		t.Fatalf("HashDocumentContent: %v", err)
	}
	h2, err := HashDocumentContent(d)
	if err != nil {
		t.Fatalf("HashDocumentContent: %v", err)
	}
	if h1 != h2 {
		t.Fatalf("HashDocumentContent should be stable across calls with no edits: %q != %q", h1, h2)
	}

	d.Cursor, d.Anchor = d.Len(), d.Len()
	d.Insert("!")
	h3, err := HashDocumentContent(d)
	if err != nil {
		t.Fatalf("HashDocumentContent: %v", err)
	}
	if h3 == h1 {
		t.Fatalf("HashDocumentContent should change once the document's content changes")
	}
}
