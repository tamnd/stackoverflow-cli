package stackoverflow

import (
	"testing"

	"github.com/tamnd/any-cli/kit"
)

// These tests are offline: they exercise the URI driver's pure string functions
// and the host wiring (scheme, Classify, Locate, Mint), which need no network.

func TestDomainInfo(t *testing.T) {
	info := Domain{}.Info()
	if info.Scheme != "stackoverflow" {
		t.Errorf("Scheme = %q, want stackoverflow", info.Scheme)
	}
	if len(info.Hosts) == 0 || info.Hosts[0] != Host {
		t.Errorf("Hosts = %v, want [%s]", info.Hosts, Host)
	}
	if info.Identity.Binary != "stackoverflow" {
		t.Errorf("Identity.Binary = %q, want stackoverflow", info.Identity.Binary)
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		in  string
		typ string
		id  string
		ok  bool
	}{
		{"11227809", "question", "11227809", true},
		{"https://stackoverflow.com/questions/11227809/why-is-processing-a-sorted-array-faster", "question", "11227809", true},
		{"https://stackoverflow.com/questions/927358/", "question", "927358", true},
		{"not-a-number", "", "", false},
		{"", "", "", false},
	}
	for _, tc := range cases {
		typ, id, err := Domain{}.Classify(tc.in)
		if tc.ok {
			if err != nil || typ != tc.typ || id != tc.id {
				t.Errorf("Classify(%q) = (%q, %q, %v), want (%q, %q, nil)",
					tc.in, typ, id, err, tc.typ, tc.id)
			}
		} else {
			if err == nil {
				t.Errorf("Classify(%q): expected error, got (%q, %q, nil)", tc.in, typ, id)
			}
		}
	}
}

func TestLocate(t *testing.T) {
	got, err := Domain{}.Locate("question", "11227809")
	want := "https://stackoverflow.com/questions/11227809"
	if err != nil || got != want {
		t.Errorf("Locate = (%q, %v), want (%q, nil)", got, err, want)
	}

	_, err = Domain{}.Locate("page", "123")
	if err == nil {
		t.Error("Locate with unknown type should return error")
	}
}

func TestParseQuestionID(t *testing.T) {
	cases := []struct {
		in   string
		want int
	}{
		{"11227809", 11227809},
		{"https://stackoverflow.com/questions/11227809/why-is-processing", 11227809},
		{"https://stackoverflow.com/questions/927358/", 927358},
		{"", 0},
		{"not-a-number", 0},
		{"0", 0},
	}
	for _, tc := range cases {
		got := parseQuestionID(tc.in)
		if got != tc.want {
			t.Errorf("parseQuestionID(%q) = %d, want %d", tc.in, got, tc.want)
		}
	}
}

// TestHostWiring mounts the driver in a kit Host and checks that the Question
// type mints to the expected URI.
func TestHostWiring(t *testing.T) {
	h, err := kit.Open()
	if err != nil {
		t.Fatal(err)
	}

	q := Question{
		QuestionID:  11227809,
		Title:       "Why is processing a sorted array faster than an unsorted array?",
		Score:       27000,
		AnswerCount: 27,
		Link:        "https://stackoverflow.com/questions/11227809",
		IsAnswered:  true,
		Tags:        []string{"java", "c++", "performance"},
	}
	u, err := h.Mint(q)
	if err != nil {
		t.Fatalf("Mint: %v", err)
	}
	if want := "stackoverflow://question/11227809"; u.String() != want {
		t.Errorf("Mint = %q, want %q", u.String(), want)
	}
}

func TestDomainRegistration(t *testing.T) {
	domains := kit.Domains()
	found := false
	for _, d := range domains {
		if d == "stackoverflow" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("stackoverflow not found in registered domains: %v", domains)
	}
}
