package cmd

import (
	"context"
	"fmt"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/LeviathanXCDN/leviathan-x-toolkit/pkg/credentials"
	"github.com/LeviathanXCDN/leviathan-x-toolkit/pkg/leviathan"
)

type screen uint8

const (
	browseScreen screen = iota
	inputScreen
	workingScreen
	resultScreen
	keyScreen
	introScreen
)

type operationGroup struct {
	name  string
	items []leviathan.Operation
}

type workspace struct {
	width, height int
	screen        screen
	introFrame    int
	groups        []operationGroup
	group, cursor int
	input         string
	notice        string
	op            leviathan.Operation
	page          int
	pagination    pageInfo
	scroll        int
	result        string
	lines         []string
	failed        bool
	quota         string
	requestID     int
	cancel        context.CancelFunc
}

type requestFinished struct {
	id       int
	response leviathan.Response
	message  string
	err      error
}

func newWorkspace() *workspace {
	groups := make([]operationGroup, 0, 6)
	for _, op := range leviathan.Operations() {
		if len(groups) == 0 || groups[len(groups)-1].name != op.Group {
			groups = append(groups, operationGroup{name: op.Group})
		}
		group := &groups[len(groups)-1]
		group.items = append(group.items, op)
	}
	return &workspace{width: 80, height: 24, groups: groups}
}

func runTUI() error {
	model := newWorkspace()
	if os.Getenv("LEVX_NO_ANIMATION") == "" && os.Getenv("FENRIR_NO_ANIMATION") == "" {
		model.screen = introScreen
	}
	_, err := tea.NewProgram(model).Run()
	return err
}

func (m *workspace) Init() tea.Cmd {
	if m.screen == introScreen {
		return nextIntroFrame()
	}
	return nil
}

func (m *workspace) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		if m.screen == resultScreen {
			m.wrapResult()
			m.moveScroll(0)
		}
	case introTick:
		if m.screen == introScreen {
			m.introFrame++
			if m.introFrame < introFrames {
				return m, nextIntroFrame()
			}
			m.screen = browseScreen
		}
	case requestFinished:
		if m.screen == workingScreen && msg.id == m.requestID {
			m.finish(msg)
		}
	case tea.PasteMsg:
		if m.screen == inputScreen || m.screen == keyScreen {
			m.appendInput(msg.Content)
		}
	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	}
	return m, nil
}

func (m *workspace) handleKey(msg tea.KeyPressMsg) tea.Cmd {
	key := msg.String()
	if key == "ctrl+c" {
		m.cancelWork()
		return tea.Quit
	}
	if key == "esc" {
		if m.screen == browseScreen {
			return tea.Quit
		}
		m.cancelWork()
		m.screen, m.input, m.notice = browseScreen, "", ""
		return nil
	}

	switch m.screen {
	case introScreen:
		if key == "enter" || key == "kpenter" {
			m.screen = browseScreen
		}
	case browseScreen:
		switch key {
		case "left", "h":
			m.group = (m.group + len(m.groups) - 1) % len(m.groups)
			m.cursor = 0
		case "right", "l", "tab":
			m.group = (m.group + 1) % len(m.groups)
			m.cursor = 0
		case "up", "k":
			m.cursor = max(m.cursor-1, 0)
		case "down", "j":
			m.cursor = min(m.cursor+1, len(m.groups[m.group].items)-1)
		case "q":
			return tea.Quit
		case "ctrl+k":
			m.screen, m.op = keyScreen, leviathan.Operation{}
			m.input, m.notice = "", ""
		case "enter", "kpenter":
			m.op = m.groups[m.group].items[m.cursor]
			m.input, m.notice = "", ""
			if m.op.Input == leviathan.NoInput {
				return m.startOperation(1)
			}
			m.screen = inputScreen
		}
	case inputScreen, keyScreen:
		switch key {
		case "enter", "kpenter":
			return m.submit()
		case "backspace":
			runes := []rune(m.input)
			if len(runes) > 0 {
				m.input = string(runes[:len(runes)-1])
			}
			m.notice = ""
		case "ctrl+u":
			m.input, m.notice = "", ""
		default:
			m.appendInput(msg.Key().Text)
		}
	case resultScreen:
		switch key {
		case "up", "k":
			m.moveScroll(-1)
		case "down", "j":
			m.moveScroll(1)
		case "pgup":
			m.moveScroll(-m.resultHeight())
		case "pgdown":
			m.moveScroll(m.resultHeight())
		case "home":
			m.scroll = 0
		case "end":
			m.scroll = max(len(m.lines)-m.resultHeight(), 0)
		case "left":
			if m.pagination.previous {
				return m.startOperation(m.page - 1)
			}
		case "right":
			if m.pagination.next {
				return m.startOperation(m.page + 1)
			}
		case "e":
			if m.op.Input != leviathan.NoInput {
				m.screen, m.notice = inputScreen, ""
			}
		}
	}
	return nil
}

func (m *workspace) appendInput(value string) {
	for _, r := range safeReportText(value) {
		if len(m.input)+len(string(r)) > 2048 {
			break
		}
		m.input += string(r)
	}
	m.notice = ""
}

func (m *workspace) submit() tea.Cmd {
	input := strings.TrimSpace(m.input)
	if m.screen == keyScreen {
		if !strings.HasPrefix(input, "lev_") || len(input) <= len("lev_") || strings.ContainsAny(input, " \t") {
			m.notice = "Enter a Leviathan X key beginning with lev_."
			return nil
		}
		m.input = ""
		return m.startRequest(func(ctx context.Context) requestFinished {
			return validateAndSaveKey(ctx, input)
		})
	}

	normalized, err := m.op.Normalize(input)
	if err != nil {
		m.notice = err.Error()
		return nil
	}
	m.input = normalized
	return m.startOperation(1)
}

func validateAndSaveKey(ctx context.Context, key string) requestFinished {
	client, err := leviathan.New(key)
	if err != nil {
		return requestFinished{err: err}
	}
	response, err := client.Get(ctx, "/key/status", nil)
	if err != nil {
		return requestFinished{response: response, err: err}
	}
	if err := ctx.Err(); err != nil {
		return requestFinished{err: err}
	}
	persisted, err := credentials.Save(credentials.Leviathan, key)
	message := "Leviathan X key verified and saved in the OS credential store."
	if !persisted || err != nil {
		message = "Leviathan X key verified for this session. The OS credential store is unavailable."
	}
	return requestFinished{response: response, message: message}
}

func (m *workspace) startOperation(page int) tea.Cmd {
	m.page = page
	op, input := m.op, m.input
	return m.startRequest(func(ctx context.Context) requestFinished {
		client, err := leviathan.NewFromEnv()
		if err != nil {
			return requestFinished{err: err}
		}
		response, err := client.Execute(ctx, op, input, page, nil)
		return requestFinished{response: response, err: err}
	})
}

func (m *workspace) startRequest(work func(context.Context) requestFinished) tea.Cmd {
	m.cancelWork()
	ctx, cancel := context.WithCancel(context.Background())
	m.cancel = cancel
	m.requestID++
	id := m.requestID
	m.screen, m.scroll, m.failed = workingScreen, 0, false
	m.pagination = pageInfo{}
	return func() tea.Msg {
		msg := work(ctx)
		msg.id = id
		return msg
	}
}

func (m *workspace) cancelWork() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
}

func (m *workspace) finish(msg requestFinished) {
	m.cancelWork()
	m.screen = resultScreen
	response := msg.response
	if response.QuotaTier != "" && response.QuotaRemaining != "" && response.QuotaLimit != "" {
		m.quota = fmt.Sprintf("%s  ·  %s/%s credits", quotaValue(response.QuotaTier),
			quotaValue(response.QuotaRemaining), quotaValue(response.QuotaLimit))
	}
	switch {
	case msg.err != nil:
		m.failed = true
		m.result = safeReportText(msg.err.Error())
		if m.op.Paged && m.page > 1 {
			m.pagination.previous = true
		}
	case msg.message != "":
		m.result = msg.message
	default:
		m.result, m.pagination = formatAPIResponse(m.op, response, m.page)
	}
	m.wrapResult()
}

func (m *workspace) moveScroll(delta int) {
	if m.screen == resultScreen {
		m.scroll = min(max(m.scroll+delta, 0), max(len(m.lines)-m.resultHeight(), 0))
	}
}
