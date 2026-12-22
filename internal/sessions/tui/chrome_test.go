package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/stretchr/testify/require"

	"github.com/anthropics/anthropic-cli/v2/internal/sessions/sessiontest"
	"github.com/anthropics/anthropic-cli/v2/internal/sessions/timeline"
)

func TestStatusHintAndFooterLines(t *testing.T) {
	f := timeline.NewFold()
	f.Reset(sessiontest.Canonical(t))
	status := f.Status()
	require.Len(t, status.Pending, 1)
	require.Equal(t, "e28100", status.Pending[0].Use.ID)

	golden(t, `
 Fix flaky retry test · coder · ! awaiting approval                                            live
`, statusLine("Fix flaky retry test", "coder", status, "live", nil, "⠙", 100))

	u := f.TotalUsage()
	golden(t, `
 Fix flaky retry test · coder · ○ idle                                           live · ↑9.8k ↓1.1k
`, statusLine("Fix flaky retry test", "coder", timeline.Status{State: "idle"}, "live", &u, "⠙", 100))

	golden(t, `
   Enter send · Alt-Enter newline · Esc interrupt · PgUp/PgDn scroll · Ctrl-O detail  Ctrl-C detach
`, hintLine(modeCompose, false, true, "", 100))
	require.NotContains(t, hintLine(modeCompose, false, false, "", 80), "PgUp", "scroll hint only at width >= 100")
	require.Contains(t, hintLine(modeCompose, true, false, "", 100), "Ctrl-O detail: on")
	url := "https://platform.claude.com/workspaces/default/sessions/sesn_011CZkZAtmR3yMPDzynEDxu7"
	golden(t, `
   sesn_011CZkZAtmR3yMPDzynEDxu7  …tform.claude.com/workspaces/default/sessions/sesn_011CZkZAtmR3yMPDzynEDxu7
`, metaLine("sesn_011CZkZAtmR3yMPDzynEDxu7", url, 110))
	require.Equal(t, "   sesn_x", trimLines(metaLine("sesn_x", url, 20)), "too narrow: id only")
	require.Equal(t, "   sesn_x", trimLines(metaLine("sesn_x", "", 200)), "no link: id only")
	require.Contains(t, metaLine("sesn_x", url, 200), "  "+url, "fits whole")
	require.Contains(t, hintLine(modeCompose, false, false, "boom", 100), "boom")
}

func TestMetaLineWideUnicodeDoesNotPanic(t *testing.T) {
	urls := []string{
		"https://platform.claude.com/sessions/" + strings.Repeat("界", 20),
		strings.Repeat("漢", 30),
		"https://example.com/" + strings.Repeat("🚀", 25),
		"https://example.com/" + strings.Repeat("e\u0301界", 20),
	}
	for _, u := range urls {
		for width := 10; width <= 90; width++ {
			var line string
			require.NotPanics(t, func() {
				line = metaLine("sesn_x", u, width)
			}, "url=%q width=%d", u, width)
			if width >= 25 {
				require.LessOrEqual(t, lipgloss.Width(line), width-1, "line exceeded terminal width %d: %q", width-1, line)
			}
		}
	}
	// Verify exact cell-width fit on narrow terminal with wide CJK tail.
	// left = "   sesn_x" (width 9): width=26 gives room=14 (budget=13 -> 6 CJK), width=27 gives room=15 (budget=14 -> 7 CJK).
	got26 := metaLine("sesn_x", "https://example.com/"+strings.Repeat("界", 20), 26)
	require.Contains(t, got26, "…界界界界界界")
	require.NotContains(t, got26, "…界界界界界界界")
	require.LessOrEqual(t, lipgloss.Width(got26), 25)
	got27 := metaLine("sesn_x", "https://example.com/"+strings.Repeat("界", 20), 27)
	require.Contains(t, got27, "…界界界界界界界")
	require.LessOrEqual(t, lipgloss.Width(got27), 26)
}
