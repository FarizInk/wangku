package passwords_test

import (
	"encoding/base64"
	"fmt"
	"strings"
	"testing"

	"golang.org/x/crypto/argon2"

	"app/passwords"
)

// Made by Bun: Bun.password.hash("rahasia123", {algorithm: "argon2id"}).
const bunHash = "$argon2id$v=19$m=65536,t=2,p=1$3eRTNbq3PMKQtlrTIgFKJkdwC/6ufJ1JkUWhBwjTR6k$5Hv1/3qr8F4P9MemHZyYoyEU6arhaUuJPWUPcAbb6oM"

func TestVerifiesHashMadeByBun(t *testing.T) {
	ok, err := passwords.Verify("rahasia123", bunHash)
	if err != nil || !ok {
		t.Fatalf("Verify = %v, %v", ok, err)
	}
	ok, err = passwords.Verify("wrong", bunHash)
	if err != nil || ok {
		t.Fatalf("wrong password: %v, %v", ok, err)
	}
}

func TestHashRoundTrip(t *testing.T) {
	h, err := passwords.Hash("s3cret")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(h, "$argon2id$v=19$m=65536,t=2,p=1$") {
		t.Errorf("hash = %s", h)
	}
	if ok, err := passwords.Verify("s3cret", h); err != nil || !ok {
		t.Errorf("round trip: %v %v", ok, err)
	}
	if ok, _ := passwords.Verify("other", h); ok {
		t.Error("wrong password verified")
	}
	h2, _ := passwords.Hash("s3cret")
	if h == h2 {
		t.Error("salt is not random")
	}
}

func TestMalformedHashIsAnError(t *testing.T) {
	for _, bad := range []string{"", "x", "$argon2i$v=19$m=1,t=1,p=1$AA$AA", "$argon2id$v=19$m=65536,t=2,p=1$!!$AA", "$argon2id$v=19$m=0,t=0,p=0$AA$AA", "$argon2id$v=19$m=2097152,t=2,p=1$AA$AA", "$argon2id$v=19$m=65536,t=1000,p=1$AA$AA"} {
		if ok, err := passwords.Verify("a", bad); ok || err == nil {
			t.Errorf("Verify(%q) = %v, %v", bad, ok, err)
		}
	}
}

// Verify must read m/t/p from the stored hash, not assume the defaults.
func TestVerifyReadsNonDefaultParams(t *testing.T) {
	salt := []byte("0123456789abcdef")
	key := argon2.IDKey([]byte("pw"), salt, 1, 19456, 1, 32)
	enc := base64.RawStdEncoding
	phc := fmt.Sprintf("$argon2id$v=19$m=19456,t=1,p=1$%s$%s", enc.EncodeToString(salt), enc.EncodeToString(key))

	if ok, err := passwords.Verify("pw", phc); err != nil || !ok {
		t.Fatalf("Verify = %v, %v", ok, err)
	}
	if ok, _ := passwords.Verify("nope", phc); ok {
		t.Error("wrong password verified")
	}
}
