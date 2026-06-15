package stackoverflow

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/tamnd/any-cli/kit"
	"github.com/tamnd/any-cli/kit/errs"
)

// domain.go exposes the stackoverflow package as a kit Domain so that a
// multi-domain host (ant) can blank-import this package and immediately serve
// stackoverflow:// URIs:
//
//	import _ "github.com/tamnd/stackoverflow-cli/stackoverflow"
//
// The init below registers it. The same Domain also builds the standalone so
// binary (see cli.NewApp), so the binary and a host share one source of truth
// for client setup and operation wiring.
//
// Operations wired here:
//
//   - question   single question by id (resolver; seeds the Mint index)
//   - hot        questions sorted by activity
//   - bounties   questions with active bounties
//   - unanswered questions with no accepted answer
//   - search     questions matching a title keyword
func init() { kit.Register(Domain{}) }

// Domain is the stackoverflow kit driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "stackoverflow",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "stackoverflow",
			Short:  "A command line for Stack Overflow.",
			Long: `A command line for Stack Overflow.

so reads Stack Overflow through the public Stack Exchange API v2.3.
No API key is required. It returns records as table, JSON, JSONL, CSV, TSV, or URLs.

so is an independent tool and is not affiliated with Stack Overflow or Stack Exchange, Inc.`,
			Site: Host,
			Repo: "https://github.com/tamnd/stackoverflow-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newKitClient)

	// question: single question by id. Single+Resolver seeds the Mint index so
	// kit can turn any Question back into its canonical URI.
	kit.Handle(app, kit.OpMeta{
		Name:     "question",
		Group:    "read",
		Single:   true,
		Resolver: true,
		Summary:  "Fetch a question by id or URL",
		URIType:  "question",
		Args:     []kit.Arg{{Name: "ref", Help: "question id or URL"}},
	}, getQuestion)

	// hot: questions sorted by recent activity.
	kit.Handle(app, kit.OpMeta{
		Name:    "hot",
		Group:   "browse",
		List:    true,
		Summary: "List hot questions on Stack Overflow",
		URIType: "question",
	}, listHot)

	// bounties: questions with an active bounty.
	kit.Handle(app, kit.OpMeta{
		Name:    "bounties",
		Group:   "browse",
		List:    true,
		Summary: "List questions with active bounties",
		URIType: "question",
	}, listBounties)

	// unanswered: questions with no accepted answer.
	kit.Handle(app, kit.OpMeta{
		Name:    "unanswered",
		Group:   "browse",
		List:    true,
		Summary: "List unanswered questions",
		URIType: "question",
	}, listUnanswered)

	// search: questions matching a title keyword.
	kit.Handle(app, kit.OpMeta{
		Name:    "search",
		Group:   "browse",
		List:    true,
		Summary: "Search questions by title keyword",
		URIType: "question",
		Args:    []kit.Arg{{Name: "query", Help: "search keywords"}},
	}, searchQuestions)
}

// Host is the canonical hostname this domain claims.
const Host = "stackoverflow.com"

// newKitClient builds a Client from the kit-resolved Config.
func newKitClient(_ context.Context, cfg kit.Config) (any, error) {
	c := DefaultConfig()
	if cfg.UserAgent != "" {
		c.UserAgent = cfg.UserAgent
	}
	if cfg.Rate > 0 {
		c.Rate = cfg.Rate
	}
	if cfg.Retries > 0 {
		c.Retries = cfg.Retries
	}
	if cfg.Timeout > 0 {
		c.Timeout = cfg.Timeout
	}
	return NewClient(c), nil
}

// --- inputs ---

type questionRef struct {
	Ref    string  `kit:"arg" help:"question id or URL"`
	Client *Client `kit:"inject"`
}

type listInput struct {
	Limit  int     `kit:"flag,inherit" help:"max results (default 25)"`
	Client *Client `kit:"inject"`
}

type searchInput struct {
	Query  string  `kit:"arg" help:"search keywords"`
	Limit  int     `kit:"flag,inherit" help:"max results (default 25)"`
	Client *Client `kit:"inject"`
}

// --- handlers ---

func getQuestion(ctx context.Context, in questionRef, emit func(Question) error) error {
	id := parseQuestionID(in.Ref)
	if id == 0 {
		return errs.Usage("cannot parse question id from %q", in.Ref)
	}
	q, err := in.Client.GetQuestion(ctx, id)
	if err != nil {
		return mapKitErr(err)
	}
	return emit(q)
}

func listHot(ctx context.Context, in listInput, emit func(Question) error) error {
	qs, err := in.Client.Questions(ctx, "hot", in.Limit)
	if err != nil {
		return mapKitErr(err)
	}
	for _, q := range qs {
		if err := emit(q); err != nil {
			return err
		}
	}
	return nil
}

func listBounties(ctx context.Context, in listInput, emit func(Question) error) error {
	qs, err := in.Client.FeaturedQuestions(ctx, in.Limit)
	if err != nil {
		return mapKitErr(err)
	}
	for _, q := range qs {
		if err := emit(q); err != nil {
			return err
		}
	}
	return nil
}

func listUnanswered(ctx context.Context, in listInput, emit func(Question) error) error {
	qs, err := in.Client.UnansweredQuestions(ctx, in.Limit)
	if err != nil {
		return mapKitErr(err)
	}
	for _, q := range qs {
		if err := emit(q); err != nil {
			return err
		}
	}
	return nil
}

func searchQuestions(ctx context.Context, in searchInput, emit func(Question) error) error {
	if in.Query == "" {
		return errs.Usage("search requires a query argument")
	}
	qs, err := in.Client.Search(ctx, in.Query, "", "", in.Limit)
	if err != nil {
		return mapKitErr(err)
	}
	for _, q := range qs {
		if err := emit(q); err != nil {
			return err
		}
	}
	return nil
}

// --- Resolver ---

// Classify turns a Stack Overflow question URL or bare numeric id into the
// canonical (type, id) pair so `ant resolve` and `ant url` need no network.
func (Domain) Classify(input string) (uriType, id string, err error) {
	n := parseQuestionID(input)
	if n == 0 {
		return "", "", errs.Usage("unrecognized stackoverflow reference: %q", input)
	}
	return "question", strconv.Itoa(n), nil
}

// Locate is the inverse: the live https URL for a (type, id).
func (Domain) Locate(uriType, id string) (string, error) {
	if uriType != "question" {
		return "", errs.Usage("stackoverflow has no resource type %q", uriType)
	}
	return fmt.Sprintf("https://%s/questions/%s", Host, id), nil
}

// --- helpers ---

// parseQuestionID extracts a numeric question id from a full Stack Overflow
// URL, a stackoverflow://question/<id> URI, or a bare numeric string. Returns 0
// when the input cannot be recognized.
func parseQuestionID(input string) int {
	input = strings.TrimSpace(input)
	if input == "" {
		return 0
	}
	// Bare numeric id.
	if n, err := strconv.Atoi(input); err == nil && n > 0 {
		return n
	}
	// Extract id from a URL path containing /questions/<id>.
	const marker = "/questions/"
	idx := strings.Index(input, marker)
	if idx >= 0 {
		rest := input[idx+len(marker):]
		// Take digits up to the next slash or end.
		end := 0
		for end < len(rest) && rest[end] >= '0' && rest[end] <= '9' {
			end++
		}
		if end > 0 {
			if n, err := strconv.Atoi(rest[:end]); err == nil && n > 0 {
				return n
			}
		}
	}
	return 0
}

// mapKitErr converts library sentinel errors to kit error kinds so that a host
// renders the same outcomes the standalone binary does.
func mapKitErr(err error) error {
	if err == nil {
		return nil
	}
	if err == ErrNotFound {
		return errs.NotFound("%s", err.Error())
	}
	if err == ErrQuotaExceeded {
		return errs.RateLimited("%s", err.Error())
	}
	return err
}
