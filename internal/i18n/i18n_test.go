package i18n

import (
	"testing"

	"github.com/ikerbrandao/Apolo/internal/engine"
)

func TestEveryLanguageIsComplete(t *testing.T) {
	for lang, tx := range Languages {
		for r := engine.Unknown; r <= engine.NoLogin; r++ {
			if m := tx.Reasons[r]; m.What == "" || m.Fix == "" {
				t.Errorf("%s: reason %d is not explained", lang, r)
			}
		}
		for s := engine.Waiting; s <= engine.Failed; s++ {
			if tx.Stages[s] == "" {
				t.Errorf("%s: stage %d has no name", lang, s)
			}
		}
		for _, f := range []string{engine.MP3, engine.M4A, engine.Opus, engine.FLAC} {
			if tx.About[f] == "" {
				t.Errorf("%s: format %s is not described", lang, f)
			}
		}
	}
}

func TestFor(t *testing.T) {
	for in, want := range map[string]*Text{"pt-BR": &portuguese, "pt_PT.UTF-8": &portuguese, "en-US": &english, "de-DE": &english, "C": &english, "": &english} {
		if For(in) != want {
			t.Errorf("%q gives the wrong language", in)
		}
	}
}
