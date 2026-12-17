package application_test

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"railkeeper/backend/internal/application"
	"railkeeper/backend/internal/infrastructure/ratelimit"
)

func TestRateLimitPersistsAttemptsInDatabase(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	first := application.NewRateLimitService(db)
	second := application.NewRateLimitService(db)

	allowed, err := first.Allow(ctx, "login", "127.0.0.1", 2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("first attempt should be allowed")
	}

	allowed, err = second.Allow(ctx, "login", "127.0.0.1", 2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if !allowed {
		t.Fatal("second attempt should be allowed")
	}

	allowed, err = first.Allow(ctx, "login", "127.0.0.1", 2, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if allowed {
		t.Fatal("third attempt should be blocked across service instances")
	}
}

func TestRateLimitCleanupPreservesLongerWindowsInOtherScopes(t *testing.T) {
	db := testDB(t)
	ctx := t.Context()
	oldAttempt := time.Now().UTC().Add(-10 * time.Minute).Format(time.RFC3339Nano)
	for _, scope := range []string{"login", "bug_report_attempt", "bug_report_new"} {
		if _, err := db.ExecContext(ctx, `
INSERT INTO rate_limit_attempts(id, scope, key, attempted_at) VALUES(?, ?, ?, ?)`,
			scope, scope, "user-1", oldAttempt); err != nil {
			t.Fatal(err)
		}
	}
	service := application.NewRateLimitService(db)
	allowed, err := service.Allow(ctx, "login", "user-1", 1, 5*time.Minute)
	if err != nil || !allowed {
		t.Fatalf("expired login attempt should be pruned: allowed=%v err=%v", allowed, err)
	}
	for _, scope := range []string{"bug_report_attempt", "bug_report_new"} {
		allowed, err := service.Allow(ctx, scope, "user-1", 1, time.Hour)
		if err != nil || allowed {
			t.Fatalf("hourly %s limit must survive login cleanup: allowed=%v err=%v", scope, allowed, err)
		}
	}
}

func TestCombinedRateLimitExpiresWithoutDebitingDeniedUsers(t *testing.T) {
	store := ratelimit.NewStore(testDB(t))
	now := time.Date(2026, 12, 17, 4, 0, 0, 0, time.UTC)
	attempt := ratelimit.Attempt{Scope: "fixture", Limit: 1, GlobalLimit: 2, Window: time.Minute}
	check := func(actor string, at time.Time, want bool) {
		t.Helper()
		attempt.Key, attempt.Now = actor, at
		allowed, err := store.Allow(t.Context(), attempt)
		if err != nil || allowed != want {
			t.Fatalf("admission for %s at %s = %v, %v; want %v", actor, at, allowed, err, want)
		}
	}
	check("first", now, true)
	check("first", now.Add(time.Millisecond), false)
	check("second", now.Add(500*time.Millisecond), true)
	check("third", now.Add(time.Second), false)
	check("third", now.Add(time.Minute), true)
	check("fourth", now.Add(time.Minute+time.Millisecond), false)
	check("fourth", now.Add(time.Minute+500*time.Millisecond), true)
}

func TestCombinedRateLimitIsAtomicAcrossServiceInstances(t *testing.T) {
	db := testDB(t)
	limiters := []*application.RateLimitService{
		application.NewRateLimitService(db), application.NewRateLimitService(db),
	}
	const perUser, global = 2, 5
	type result struct {
		actor   int
		allowed bool
		err     error
	}
	results := make(chan result, 24)
	var requests sync.WaitGroup
	for index := range cap(results) {
		requests.Go(func() {
			actor := index % 4
			allowed, err := limiters[(index/4)%len(limiters)].AllowWithGlobal(
				t.Context(), "fixture", fmt.Sprint(actor), perUser, global, time.Minute,
			)
			results <- result{actor: actor, allowed: allowed, err: err}
		})
	}
	requests.Wait()
	close(results)
	count, countsByActor := 0, map[int]int{}
	for result := range results {
		if result.err != nil {
			t.Fatal(result.err)
		}
		if result.allowed {
			count++
			countsByActor[result.actor]++
		}
	}
	if count != global {
		t.Fatalf("admitted %d requests, want %d", count, global)
	}
	for actor, count := range countsByActor {
		if count > perUser {
			t.Fatalf("admitted %d requests for user %d, want at most %d", count, actor, perUser)
		}
	}
}
