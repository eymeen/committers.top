package top

import (
	"testing"

	"most-active-github-users-counter/github"
)

// ---------------------------------------------------------------------------
// locationMatchesThreshold tests
// ---------------------------------------------------------------------------

func TestLocationMatchesThreshold_WorldwidePassthrough(t *testing.T) {
	// Empty keyword list means worldwide query — always pass.
	if !locationMatchesThreshold("uk mx germany", []string{}, 2) {
		t.Fatal("worldwide query should always match")
	}
}

func TestLocationMatchesThreshold_ExactFirstToken(t *testing.T) {
	// "uk" is the very first token — should match.
	if !locationMatchesThreshold("uk mx ksa germany france", []string{"uk", "england"}, 2) {
		t.Fatal("'uk' in first token should match UK keywords")
	}
}

func TestLocationMatchesThreshold_ExactSecondToken(t *testing.T) {
	// "mx" is the second token — should still pass with threshold=2.
	if !locationMatchesThreshold("uk mx ksa germany france", []string{"mx", "mexico"}, 2) {
		t.Fatal("'mx' in second token should pass within threshold=2")
	}
}

func TestLocationMatchesThreshold_ThirdTokenExcluded(t *testing.T) {
	// "ksa" is the third token — should NOT match with threshold=2.
	if locationMatchesThreshold("uk mx ksa germany france", []string{"ksa", "saudi", "riyadh"}, 2) {
		t.Fatal("'ksa' beyond threshold=2 should NOT match")
	}
}

func TestLocationMatchesThreshold_CaseInsensitive(t *testing.T) {
	if !locationMatchesThreshold("UK, Egypt", []string{"uk"}, 2) {
		t.Fatal("match should be case-insensitive")
	}
}

func TestLocationMatchesThreshold_CityBeforeCountry(t *testing.T) {
	// A typical "City, Country" format — city is token 1, country is token 2.
	if !locationMatchesThreshold("Cairo, Egypt", []string{"egypt", "cairo"}, 2) {
		t.Fatal("'Cairo, Egypt' should match Egypt keywords")
	}
}

func TestLocationMatchesThreshold_MultiWordKeyword(t *testing.T) {
	// "hong+kong" keyword normalised to "hong kong" — should match.
	if !locationMatchesThreshold("Hong Kong", []string{"hong+kong"}, 2) {
		t.Fatal("multi-word keyword 'hong+kong' should match 'Hong Kong'")
	}
}

func TestLocationMatchesThreshold_MultiWordKeywordExcluded(t *testing.T) {
	// "hong kong" would need both tokens — ok within threshold 2.
	// But if some other city is in token 1 & 2 it should not match.
	if locationMatchesThreshold("Berlin, Germany", []string{"hong+kong"}, 2) {
		t.Fatal("'Berlin, Germany' should NOT match 'hong+kong'")
	}
}

func TestLocationMatchesThreshold_AbuserWithManyCountries(t *testing.T) {
	abuser := "uk mx ksa drc cog togo cuba peru pk mali oman usa rsa rok uae mk cod macau laos iraq qatar gabon kosovo haiti benin syria chile niger yemen ghana nepal sudan kenya japan china india egypt italy spain france russia ukraine germany norway sweden finland"
	// Only "uk" and "mx" are in first two tokens.
	cases := []struct {
		keywords []string
		want     bool
		label    string
	}{
		{[]string{"uk", "england"}, true, "UK should pass (token 1)"},
		{[]string{"mx", "mexico"}, true, "Mexico should pass (token 2)"},
		{[]string{"germany", "deutschland", "berlin"}, false, "Germany should fail (beyond threshold)"},
		{[]string{"india", "mumbai", "delhi"}, false, "India should fail (beyond threshold)"},
		{[]string{"france", "paris"}, false, "France should fail (beyond threshold)"},
		{[]string{"egypt", "cairo"}, false, "Egypt should fail (beyond threshold)"},
	}
	for _, c := range cases {
		got := locationMatchesThreshold(abuser, c.keywords, 2)
		if got != c.want {
			t.Errorf("%s: got %v, want %v", c.label, got, c.want)
		}
	}
}

func TestLocationMatchesThreshold_LondonUK(t *testing.T) {
	// Real location "London, UK" — city is token 1, "uk" is token 2.
	if !locationMatchesThreshold("London, UK", []string{"uk", "england", "london"}, 2) {
		t.Fatal("'London, UK' should match UK keywords")
	}
}

func TestLocationMatchesThreshold_ZeroThresholdDefaultsTo2(t *testing.T) {
	// threshold=0 → defaults to 2. Third token "ksa" should still fail.
	if locationMatchesThreshold("uk mx ksa", []string{"ksa"}, 0) {
		t.Fatal("threshold=0 defaults to 2; 'ksa' at position 3 should fail")
	}
}

// ---------------------------------------------------------------------------
// FilterByLocationThreshold tests
// ---------------------------------------------------------------------------

func makeResults(locations ...string) github.GithubSearchResults {
	users := make([]github.User, len(locations))
	for i, l := range locations {
		users[i] = github.User{Login: l, Location: l}
	}
	return github.GithubSearchResults{Users: users}
}

func TestFilterByLocationThreshold_ReducesResults(t *testing.T) {
	results := makeResults(
		"London, UK",
		"Berlin, Germany",
		"uk mx ksa germany france india",
	)
	keywords := []string{"uk", "england", "london"}
	out := FilterByLocationThreshold(results, keywords, 2)
	if len(out.Users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(out.Users))
	}
}

// ---------------------------------------------------------------------------
// IsLikelyFakeCommitter tests
// ---------------------------------------------------------------------------

func TestIsLikelyFakeCommitter_Normal(t *testing.T) {
	u := github.User{CommitsCount: 500, PullRequestsCount: 50, FollowerCount: 200}
	if IsLikelyFakeCommitter(u) {
		t.Fatal("normal developer should not be flagged")
	}
}

func TestIsLikelyFakeCommitter_TooManyCommits(t *testing.T) {
	u := github.User{CommitsCount: 80000, PullRequestsCount: 5, FollowerCount: 2}
	if !IsLikelyFakeCommitter(u) {
		t.Fatal("80k commits/year should be flagged as fake")
	}
}

func TestIsLikelyFakeCommitter_HighCommitsNoPRs(t *testing.T) {
	// 8000 commits, 0 PRs — automated push workflow.
	u := github.User{CommitsCount: 8000, PullRequestsCount: 0, FollowerCount: 50}
	if !IsLikelyFakeCommitter(u) {
		t.Fatal("high commits with zero PRs should be flagged")
	}
}

func TestIsLikelyFakeCommitter_HighCommitsNoFollowers(t *testing.T) {
	u := github.User{CommitsCount: 5000, PullRequestsCount: 3, FollowerCount: 1}
	if !IsLikelyFakeCommitter(u) {
		t.Fatal("high commits with near-zero followers should be flagged")
	}
}

func TestIsLikelyFakeCommitter_ActiveDeveloperNotFlagged(t *testing.T) {
	// Very active real developer: many commits, reasonable PRs, followers.
	u := github.User{CommitsCount: 3000, PullRequestsCount: 120, FollowerCount: 500}
	if IsLikelyFakeCommitter(u) {
		t.Fatal("active real developer should not be flagged")
	}
}

// ---------------------------------------------------------------------------
// Blacklist tests
// ---------------------------------------------------------------------------

func TestIsBlacklisted_KnownAbuser(t *testing.T) {
	for _, name := range []string{
		"themiralay", "komutan234", "buraksocial",
		"Zer0-Bug", "wajahat-ali-mir-dev", "haroonrashidzadran",
	} {
		if !IsBlacklisted(name) {
			t.Errorf("'%s' should be blacklisted", name)
		}
	}
}

func TestIsBlacklisted_NormalUser(t *testing.T) {
	if IsBlacklisted("torvalds") {
		t.Fatal("torvalds should not be blacklisted")
	}
}

func TestIsBlacklisted_CaseInsensitive(t *testing.T) {
	if !IsBlacklisted("THEMIRALAY") {
		t.Fatal("blacklist check should be case-insensitive")
	}
}

// ---------------------------------------------------------------------------
// FilterUsers integration test
// ---------------------------------------------------------------------------

func TestFilterUsers_RemovesBlacklistedAndFake(t *testing.T) {
	results := github.GithubSearchResults{
		Users: []github.User{
			{Login: "torvalds", CommitsCount: 800, PullRequestsCount: 30, FollowerCount: 1000, Location: "Portland, OR"},
			{Login: "wajahat-ali-mir-dev", CommitsCount: 200, PullRequestsCount: 1, FollowerCount: 5, Location: "uk mx ksa"},
			{Login: "fakebot", CommitsCount: 90000, PullRequestsCount: 0, FollowerCount: 0, Location: "Germany"},
		},
	}
	out := FilterUsers(results, []string{"portland", "germany", "uk", "oregon"}, 2)
	if len(out.Users) != 1 {
		t.Fatalf("expected 1 user (torvalds), got %d: %+v", len(out.Users), out.Users)
	}
	if out.Users[0].Login != "torvalds" {
		t.Fatalf("expected torvalds, got %s", out.Users[0].Login)
	}
}


