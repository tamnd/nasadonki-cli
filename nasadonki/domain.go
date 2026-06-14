// Package nasadonki exposes the NASA DONKI space weather API as a kit Domain driver.
//
// A multi-domain host (ant) enables it with a single blank import:
//
//	import _ "github.com/tamnd/nasadonki-cli/nasadonki"
//
// The same Domain also builds the standalone donki binary (see cli.NewApp).
package nasadonki

import (
	"context"
	"time"

	"github.com/tamnd/any-cli/kit"
)

func init() { kit.Register(Domain{}) }

// Domain is the nasadonki driver.
type Domain struct{}

// Info describes the scheme, the hostnames a pasted link is matched against,
// and the identity reused for the binary's help and version.
func (Domain) Info() kit.DomainInfo {
	return kit.DomainInfo{
		Scheme: "nasadonki",
		Hosts:  []string{Host},
		Identity: kit.Identity{
			Binary: "donki",
			Short:  "NASA DONKI space weather events",
			Long: `donki queries NASA's DONKI API for space weather events including solar flares,
coronal mass ejections (CMEs), solar energetic particles (SEPs), and high-speed streams (HSS).

Uses DEMO_KEY by default (30 req/hr). Set --key for higher limits (register at api.nasa.gov).`,
			Site: Host,
			Repo: "https://github.com/tamnd/nasadonki-cli",
		},
	}
}

// Register installs the client factory and every operation onto app.
func (Domain) Register(app *kit.App) {
	app.SetClient(newClient)

	kit.Handle(app, kit.OpMeta{
		Name:    "flares",
		Group:   "read",
		List:    true,
		Summary: "List solar flare events",
	}, flaresOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "cme",
		Group:   "read",
		List:    true,
		Summary: "List coronal mass ejection events",
	}, cmeOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "sep",
		Group:   "read",
		List:    true,
		Summary: "List solar energetic particle events",
	}, sepOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "hss",
		Group:   "read",
		List:    true,
		Summary: "List high speed stream events",
	}, hssOp)

	kit.Handle(app, kit.OpMeta{
		Name:    "notifications",
		Group:   "read",
		List:    true,
		Summary: "List all DONKI notification messages",
	}, notificationsOp)
}

// newClient builds the DONKI client from the host-resolved config.
func newClient(_ context.Context, cfg kit.Config) (any, error) {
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

// --- input structs ---

type dateInput struct {
	Start  string  `kit:"flag" help:"start date (YYYY-MM-DD)"`
	End    string  `kit:"flag" help:"end date (YYYY-MM-DD)"`
	Key    string  `kit:"flag" help:"NASA API key" default:"DEMO_KEY"`
	Client *Client `kit:"inject"`
}

func (d dateInput) startDate() string {
	if d.Start != "" {
		return d.Start
	}
	return time.Now().AddDate(0, 0, -30).Format("2006-01-02")
}

func (d dateInput) endDate() string {
	if d.End != "" {
		return d.End
	}
	return time.Now().Format("2006-01-02")
}

func (d dateInput) client() *Client {
	if d.Key != "" && d.Key != "DEMO_KEY" {
		d.Client.cfg.APIKey = d.Key
	}
	return d.Client
}

// --- handlers ---

func flaresOp(ctx context.Context, in dateInput, emit func(Flare) error) error {
	flares, err := in.client().Flares(ctx, in.startDate(), in.endDate())
	if err != nil {
		return err
	}
	for _, f := range flares {
		if err := emit(f); err != nil {
			return err
		}
	}
	return nil
}

func cmeOp(ctx context.Context, in dateInput, emit func(CME) error) error {
	cmes, err := in.client().CMEs(ctx, in.startDate(), in.endDate())
	if err != nil {
		return err
	}
	for _, c := range cmes {
		if err := emit(c); err != nil {
			return err
		}
	}
	return nil
}

func sepOp(ctx context.Context, in dateInput, emit func(SEP) error) error {
	seps, err := in.client().SEPs(ctx, in.startDate(), in.endDate())
	if err != nil {
		return err
	}
	for _, s := range seps {
		if err := emit(s); err != nil {
			return err
		}
	}
	return nil
}

func hssOp(ctx context.Context, in dateInput, emit func(HSS) error) error {
	hsss, err := in.client().HSSs(ctx, in.startDate(), in.endDate())
	if err != nil {
		return err
	}
	for _, h := range hsss {
		if err := emit(h); err != nil {
			return err
		}
	}
	return nil
}

func notificationsOp(ctx context.Context, in dateInput, emit func(Notification) error) error {
	notifs, err := in.client().Notifications(ctx, in.startDate(), in.endDate())
	if err != nil {
		return err
	}
	for _, n := range notifs {
		if err := emit(n); err != nil {
			return err
		}
	}
	return nil
}

// Classify turns any input into the canonical (type, id).
func (Domain) Classify(input string) (string, string, error) {
	return "event", input, nil
}

// Locate returns the live DONKI URL for a (type, id).
func (Domain) Locate(t, id string) (string, error) {
	return "https://kauai.ccmc.gsfc.nasa.gov/DONKI/view/Alert/" + id, nil
}
