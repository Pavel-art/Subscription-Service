package dto

import (
	"testing"

	"github.com/google/uuid"
)

func TestParseOptionalUUID(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		id, err := ParseOptionalUUID("")
		if err != nil || id != nil {
			t.Fatalf("got %v, %v", id, err)
		}
	})

	t.Run("valid", func(t *testing.T) {
		raw := "2f8d086c-f831-4fe8-b051-10cba611e152"
		id, err := ParseOptionalUUID(raw)
		if err != nil {
			t.Fatal(err)
		}
		if id.String() != raw {
			t.Fatalf("got %s", id)
		}
	})

	t.Run("invalid", func(t *testing.T) {
		_, err := ParseOptionalUUID("not-a-uuid")
		if err == nil {
			t.Fatal("expected error")
		}
	})
}

func TestParseOptionalUUID_roundTrip(t *testing.T) {
	orig := uuid.New()
	id, err := ParseOptionalUUID(orig.String())
	if err != nil || id == nil || *id != orig {
		t.Fatal("round trip failed")
	}
}
