package state

import (
	"context"
	"testing"
)

func TestPlayArbiterLastIntentWins(t *testing.T) {
	var arb PlayArbiter
	root := context.Background()

	epochA, ctxA := arb.Begin(root)
	if !arb.IsCurrent(epochA) {
		t.Fatal("expected track A to be current")
	}

	epochB, ctxB := arb.Begin(root)
	if arb.IsCurrent(epochA) {
		t.Fatal("stale track A must be invalidated once track B starts")
	}
	if !arb.IsCurrent(epochB) {
		t.Fatal("track B must be current")
	}
	if ctxA.Err() == nil {
		t.Fatal("expected track A context to be cancelled")
	}
	if ctxB.Err() != nil {
		t.Fatalf("track B context should stay active: %v", ctxB.Err())
	}

	arb.Invalidate()
	if arb.IsCurrent(epochB) {
		t.Fatal("track B should be invalidated after direct playback")
	}
	if ctxB.Err() == nil {
		t.Fatal("expected track B context to be cancelled on Invalidate")
	}
}

func TestAccountScopeIsolatesSwitchAndLogout(t *testing.T) {
	root := context.Background()
	scope := NewAccountScope(root, 1001)

	snap1 := scope.Snapshot()
	if !scope.Matches(snap1) {
		t.Fatal("expected snap1 to match initial account")
	}

	snap2 := scope.Reset(root, 2002)
	if snap1.Ctx.Err() == nil {
		t.Fatal("expected previous account context to be cancelled on switch")
	}
	if scope.Matches(snap1) {
		t.Fatal("old account snapshot must not match after switch")
	}
	if !scope.Matches(snap2) {
		t.Fatal("new account snapshot must match")
	}

	scope.Reset(root, 0)
	snap1Again := scope.Reset(root, 1001)
	if scope.Matches(snap1) {
		t.Fatal("old snapshot for same userID must still fail epoch check after re-login")
	}
	if !scope.Matches(snap1Again) {
		t.Fatal("new snapshot for user 1001 should match")
	}
}

func TestAccountScopePerPageRequestDedup(t *testing.T) {
	root := context.Background()
	scope := NewAccountScope(root, 42)

	kMy, snapMy, ok := scope.BeginRequest("netease-my", "")
	if !ok {
		t.Fatal("expected netease-my request to start")
	}
	if _, _, dup := scope.BeginRequest("netease-my", ""); dup {
		t.Fatal("duplicate netease-my request should be deduplicated")
	}
	kDaily, snapDaily, ok := scope.BeginRequest("netease-daily", "")
	if !ok {
		t.Fatal("netease-daily must not be blocked by netease-my")
	}
	kList, snapList, ok := scope.BeginRequest("netease-playlist", "999")
	if !ok {
		t.Fatal("netease-playlist must not be blocked by other pages")
	}
	if !scope.IsRequestBusy("netease-my", "") || !scope.IsRequestBusy("netease-daily", "") || !scope.IsRequestBusy("netease-playlist", "999") {
		t.Fatal("expected all three distinct requests to report busy")
	}

	scope.EndRequest(snapDaily, kDaily)
	if scope.IsRequestBusy("netease-daily", "") {
		t.Fatal("netease-daily should be cleared after EndRequest")
	}
	if !scope.IsRequestBusy("netease-my", "") || !scope.IsRequestBusy("netease-playlist", "999") {
		t.Fatal("other requests should remain busy")
	}

	scope.Reset(root, 99)
	if scope.IsRequestBusy("netease-my", "") || scope.IsRequestBusy("netease-playlist", "999") {
		t.Fatal("account reset must clear previous in-flight flags")
	}
	scope.EndRequest(snapMy, kMy)
	scope.EndRequest(snapList, kList)
	if _, _, ok := scope.BeginRequest("netease-my", ""); !ok {
		t.Fatal("new account should be able to start netease-my immediately")
	}
}
