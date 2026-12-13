package enc

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/elaous/opendocs/dirclient"
	"github.com/elaous/opendocs/encstore"
)

func TestExplainWrapsKnownErrorsAndKeepsTheOriginal(t *testing.T) {
	err := fmt.Errorf("unlock: %w", encstore.ErrLocked)
	got := Explain(err)
	var shown *ShownError
	if !errors.As(got, &shown) || shown.UserMessage() == "" {
		t.Fatalf("Explain(%v) = %v", err, got)
	}
	if !errors.Is(got, encstore.ErrLocked) {
		t.Fatal("the original error must stay reachable")
	}
}

func TestExplainPassesOthersAndHandledThrough(t *testing.T) {
	plain := errors.New("boom")
	if Explain(plain) != plain {
		t.Fatal("an unknown error must pass as it is")
	}
	if Explain(nil) != nil {
		t.Fatal("nil must stay nil")
	}
	if Explain(ErrHandled) != ErrHandled {
		t.Fatal("a handled error must pass as it is")
	}
	already := &ShownError{Msg: "words", Err: plain}
	if Explain(already) != error(already) {
		t.Fatal("an error already in words must pass as it is")
	}
}

func TestExplainFillsTheNumbers(t *testing.T) {
	got := Explain(&encstore.NoRoomError{Need: 10, Free: 3})
	if msg := got.Error(); !strings.Contains(msg, "10") || !strings.Contains(msg, "3") {
		t.Fatalf("message lacks the numbers: %q", msg)
	}
	if !errors.Is(got, got.(*ShownError).Err) {
		t.Fatal("the original error must stay reachable")
	}
	got = Explain(&encstore.UnreadableError{IDs: []string{"a", "b"}})
	if !strings.Contains(got.Error(), "2") {
		t.Fatalf("message lacks the count: %q", got.Error())
	}
}

func TestDirErrorNamesTheDirectoryFailures(t *testing.T) {
	for _, e := range []error{dirclient.ErrNoDirectory, dirclient.ErrSignInRequired, dirclient.ErrNotAllowed,
		dirclient.ErrProofRequired, dirclient.ErrBadProof, dirclient.ErrOwnerRequired, dirclient.ErrRateLimited} {
		got := DirError(fmt.Errorf("x: %w", e))
		var shown *ShownError
		if !errors.As(got, &shown) || !errors.Is(got, e) {
			t.Errorf("DirError(%v) = %v", e, got)
		}
	}
	var shown *ShownError
	if got := DirError(encstore.ErrLocked); !errors.As(got, &shown) {
		t.Fatalf("other errors must go through Explain: %v", got)
	}
}

func TestSeqNoteOnlyWhenTheNumberChanged(t *testing.T) {
	if SeqNote(dirclient.Key{}) != "" {
		t.Fatal("an unchanged key needs no note")
	}
	if SeqNote(dirclient.Key{SeqChanged: true}) == "" {
		t.Fatal("a changed number needs a note")
	}
}

func TestExplainAppendsTheCauseOfAFailedRollback(t *testing.T) {
	err := fmt.Errorf("%w disk gone", encstore.ErrRollbackFailed)
	if msg := Explain(err).Error(); !strings.HasSuffix(msg, "disk gone") {
		t.Fatalf("the cause must end the message: %q", msg)
	}
}
