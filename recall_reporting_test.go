package memory

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestRecallReportsSelectionBounds(t *testing.T) {
	id, p, m := fixture()
	var all []Memory
	for i := 0; i < 10; i++ {
		n := m
		n.ID = fmt.Sprintf("%02d", i)
		n.Source = strings.Repeat("界", 180)
		all = append(all, n)
	}
	q := Request{Profile: p, Task: "query concurrency"}
	r := Recall(all, id, q, time.Now())
	if len(r.Hits) != 4 || r.Matched != 10 || r.OmittedByBudget != 6 || r.OmittedByLimit != 0 || r.Bytes > 4000 {
		t.Fatalf("default budget: %+v", r)
	}
	q.ByteBudget = 16000
	r = Recall(all, id, q, time.Now())
	if len(r.Hits) != 6 || r.OmittedByBudget != 0 || r.OmittedByLimit != 4 {
		t.Fatalf("default limit: %+v", r)
	}
	q.Limit = 10
	r = Recall(all, id, q, time.Now())
	if len(r.Hits) != 10 || r.OmittedByBudget+r.OmittedByLimit != 0 {
		t.Fatalf("larger request: %+v", r)
	}
}

func TestRecallCountsIncludeEmptyAndLegacyWithoutInventingFeedback(t *testing.T) {
	id, p, m := fixture()
	s := Store{Path: filepath.Join(t.TempDir(), "memory.sqlite")}
	saved, err := s.Record(m)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.transactState(func(_ []Memory, _ map[string]bool) (*Event, error) {
		return &Event{Kind: "recall", Recall: &Usage{ID: newID(), Identity: id}}, nil
	}); err != nil {
		t.Fatal(err)
	}
	for _, q := range []Request{{Profile: p, Task: "unrelated", origin: "UserPromptSubmit"}, {Profile: p, Task: "query concurrency", origin: "UserPromptSubmit"}, {Profile: p, Initialize: true, origin: "SessionStart"}} {
		if _, err = s.Recall(id, q); err != nil {
			t.Fatal(err)
		}
	}
	other := id
	other.User = "another"
	if _, err = s.Recall(other, Request{Profile: p, Task: "unrelated"}); err != nil {
		t.Fatal(err)
	}
	d, err := s.Dashboard(id, p)
	c := d.Recalls
	if err != nil || c.Attempts != 4 || c.WithHits != 2 || c.Empty != 2 || c.Returned != 2 || c.ByOrigin["unknown"] != 1 || c.ByOrigin["SessionStart"] != 1 || c.ByOrigin["UserPromptSubmit"] != 2 || d.Usage[0].IDs == nil || d.Helpful+d.Unhelpful != 0 {
		t.Fatal(c, d.Usage, err)
	}
	for range 2 {
		if err = s.Feedback(id, p.Project, saved.ID, "one-run", true); err != nil {
			t.Fatal(err)
		}
	}
	d, err = s.Dashboard(id, p)
	if err != nil || d.Helpful != 1 || d.Unhelpful != 0 || d.Recalls.Attempts != 4 {
		t.Fatal(d.Recalls, err)
	}
}

func TestWeakOverlapKeepsTechnicalTermsAndReportedLessons(t *testing.T) {
	if onlyRoutineOverlap(set(textTerms("run test widget.go")), textTerms("test widget.go")) {
		t.Fatal("technical overlap lost")
	}
	corpus := relevanceCorpus()
	for i := range corpus {
		if corpus[i].ID == "flaky-sleep" {
			corpus[i].Helpful = 1
		}
	}
	r := Recall(corpus, Identity{Tenant: "eval", User: "eval"}, Request{Profile: Profile{Project: "evalproj"}, Task: "The worker test hangs: a goroutine leaks and go test never returns. Fix it."}, time.Now())
	for _, h := range r.Hits {
		if h.ID == "flaky-sleep" {
			return
		}
	}
	t.Fatal("explicit positive report was ignored", r.Hits)
}
