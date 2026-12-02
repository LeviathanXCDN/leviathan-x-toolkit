package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/LeviathanXCDN/leviathan-x-toolkit/pkg/leviathan"
)

func TestTechnologyEvidencePreservesServiceObservation(t *testing.T) {
	fixture := leviathan.Response{
		Data: json.RawMessage(`{"hosts":[{"ip":"8.8.8.8","services":[{"port":443,"service":"https","product":"nginx","version":"1.24.0","last_seen":"2026-12-02T09:30:18Z"}]}]}`),
	}
	report, _ := formatAPIResponse(leviathan.Operation{Label: "Technology evidence", Input: leviathan.DomainOrIP}, fixture, 1)
	for _, text := range []string{"nginx  /  https", "8.8.8.8", "port 443", "version 1.24.0", "observed 2026-12-02T09:30:18Z"} {
		if !strings.Contains(report, text) {
			t.Errorf("missing %q in %s", text, report)
		}
	}
}

func TestWorkspacePagingAndCancellation(t *testing.T) {
	model := newWorkspace()
	model.Update(tea.WindowSizeMsg{Width: 34, Height: 12})
	model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyRight}))
	model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	model.Update(tea.PasteMsg{Content: `org:"Example Org"`})
	_, command := model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter}))
	if command == nil || model.screen != workingScreen {
		t.Fatal("search did not start")
	}
	first := model.requestID
	model.Update(requestFinished{id: first, response: leviathan.Response{
		Data: json.RawMessage(`{"total":25,"limit":24,"max_pages":100,"results":[{"ip":"8.8.8.8","ports":[443]}]}`),
	}})
	view := model.View().Content
	if !strings.Contains(view, "next page") || lipgloss.Width(view) > 34 || lipgloss.Height(view) > 12 {
		t.Fatalf("invalid 34×12 result:\n%s", view)
	}
	_, command = model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyRight}))
	if command == nil || model.page != 2 {
		t.Fatal("next page did not start")
	}
	second := model.requestID
	model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEscape}))
	model.Update(requestFinished{id: second})
	if model.screen != browseScreen || model.cancel != nil {
		t.Fatal("cancelled response replaced the current screen")
	}
}

func TestKeyEntryMasksSecret(t *testing.T) {
	model := newWorkspace()
	model.Update(tea.KeyPressMsg(tea.Key{Code: 'k', Mod: tea.ModCtrl}))
	model.Update(tea.PasteMsg{Content: "lev_private"})
	if model.screen != keyScreen || strings.Contains(model.View().Content, "lev_private") {
		t.Fatal("key input was not masked")
	}
}

func TestStartupAnimationFitsAndReturnsToWorkspace(t *testing.T) {
	model := newWorkspace()
	model.screen = introScreen
	model.Update(tea.WindowSizeMsg{Width: 34, Height: 12})
	view := model.View().Content
	if !strings.Contains(view, "Enter or Esc to skip") || lipgloss.Width(view) > 34 || lipgloss.Height(view) > 12 {
		t.Fatalf("startup animation exceeds the terminal dimensions:\n%s", view)
	}
	if _, cmd := model.Update(tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})); cmd != nil || model.screen != browseScreen {
		t.Fatal("Enter must skip the animation without starting an API request")
	}
	model.screen, model.introFrame = introScreen, introFrames-1
	if _, cmd := model.Update(introTick{}); cmd != nil || model.screen != browseScreen {
		t.Fatal("the last frame must open the workspace and stop ticking")
	}
}
