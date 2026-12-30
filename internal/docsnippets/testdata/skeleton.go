// The context every docs snippet is type-checked in (see snippets_test.go).
// Declarations here are what the docs may use without declaring: keep the
// field names the docs already use, and add a stub only when several blocks
// call it. A snippet that declares a name replaces the one here.
package snip

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/jsdrews/tuilib/pkg/action"
	"github.com/jsdrews/tuilib/pkg/activity"
	"github.com/jsdrews/tuilib/pkg/alert"
	"github.com/jsdrews/tuilib/pkg/ansi"
	"github.com/jsdrews/tuilib/pkg/app"
	"github.com/jsdrews/tuilib/pkg/banner"
	"github.com/jsdrews/tuilib/pkg/breadcrumb"
	"github.com/jsdrews/tuilib/pkg/config"
	"github.com/jsdrews/tuilib/pkg/confirm"
	"github.com/jsdrews/tuilib/pkg/eventlog"
	"github.com/jsdrews/tuilib/pkg/filter"
	"github.com/jsdrews/tuilib/pkg/focus"
	"github.com/jsdrews/tuilib/pkg/form"
	"github.com/jsdrews/tuilib/pkg/geom"
	"github.com/jsdrews/tuilib/pkg/glyph"
	"github.com/jsdrews/tuilib/pkg/help"
	"github.com/jsdrews/tuilib/pkg/input"
	"github.com/jsdrews/tuilib/pkg/inspector"
	"github.com/jsdrews/tuilib/pkg/layout"
	"github.com/jsdrews/tuilib/pkg/list"
	"github.com/jsdrews/tuilib/pkg/logview"
	"github.com/jsdrews/tuilib/pkg/menu"
	"github.com/jsdrews/tuilib/pkg/metrics"
	"github.com/jsdrews/tuilib/pkg/mouse"
	"github.com/jsdrews/tuilib/pkg/output"
	"github.com/jsdrews/tuilib/pkg/palette"
	"github.com/jsdrews/tuilib/pkg/pane"
	"github.com/jsdrews/tuilib/pkg/poll"
	"github.com/jsdrews/tuilib/pkg/query"
	"github.com/jsdrews/tuilib/pkg/remote"
	"github.com/jsdrews/tuilib/pkg/resume"
	"github.com/jsdrews/tuilib/pkg/runner"
	"github.com/jsdrews/tuilib/pkg/screen"
	"github.com/jsdrews/tuilib/pkg/source"
	"github.com/jsdrews/tuilib/pkg/statusbar"
	"github.com/jsdrews/tuilib/pkg/surface"
	"github.com/jsdrews/tuilib/pkg/tab"
	"github.com/jsdrews/tuilib/pkg/table"
	"github.com/jsdrews/tuilib/pkg/textview"
	"github.com/jsdrews/tuilib/pkg/theme"
	"github.com/jsdrews/tuilib/pkg/toggle"
	"github.com/jsdrews/tuilib/pkg/tree"
)

// snippetBase gives Screen every screen.Screen method, so a snippet can
// define any of them on Screen without a conflict.
type snippetBase struct{}

func (*snippetBase) Title() string                           { return "" }
func (*snippetBase) Init() tea.Cmd                           { return nil }
func (*snippetBase) Update(tea.Msg) (screen.Screen, tea.Cmd) { return nil, nil }
func (*snippetBase) Layout() layout.Node                     { return nil }
func (*snippetBase) Help() []key.Binding                     { return nil }
func (*snippetBase) OnEnter(any) tea.Cmd                     { return nil }
func (*snippetBase) SetTheme(theme.Theme)                    {}
func (*snippetBase) IsCapturingKeys() bool                   { return false }

type Screen struct {
	snippetBase
	t          theme.Theme
	list       list.Model
	table      table.Model
	poll       poll.Model
	focus      focus.Group
	tabs       tab.Model
	menu       menu.Model
	detail     inspector.Model
	results    list.Model
	query      input.Model
	log        logview.Model
	confirm    confirm.Model
	confirmUp  bool
	alert      alert.Model
	src        source.Model
	tab        *remote.Table
	form       form.Model
	banner     banner.Model
	name       input.Model
	notify     toggle.Model
	caseToggle toggle.Model
	caseTgl    toggle.Model
	notes      pane.Pane
}
