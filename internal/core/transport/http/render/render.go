package render

import (
	"bytes"
	"fmt"
	"html/template"
	"io/fs"
	"net/http"
	"path"

	"github.com/sparxfort1ano/labtrack-313/internal/core/domain"
	"github.com/sparxfort1ano/labtrack-313/internal/core/timeutil"
)

const layout = "templates/layout.html"

// Renderer holds one parsed template set per page: layout + that page.
type Renderer struct {
	pages map[string]*template.Template
}

// Base is embedded into every page's data; the layout reads Role from it.
type Base struct {
	Role domain.Role
}

// New does templates loading and parsing on start-up.
func New(fsys fs.FS, tz *timeutil.Formatter) (*Renderer, error) {
	funcs := template.FuncMap{
		"fmtTime":           tz.Format,
		"statusLabel":       StatusLabel,
		"priorityLabel":     PriorityLabel,
		"ticketStatusLabel": TicketStatusLabel,
		"eventLabel":        EventLabel,
		"pct":               Percent,
	}

	files, err := fs.Glob(fsys, "templates/*.html")
	if err != nil {
		return nil, fmt.Errorf("glob templates: %w", err)
	}

	pages := make(map[string]*template.Template)
	for _, f := range files {
		if f == layout {
			continue
		}
		name := path.Base(f)
		t, err := template.New(name).Funcs(funcs).ParseFS(fsys, layout, f)
		if err != nil {
			return nil, fmt.Errorf("parse %s: %w", f, err)
		}
		pages[name] = t
	}
	return &Renderer{pages: pages}, nil
}

// Page renders layout + page. It renders into a buffer first, so a template
// error gives a clean 500 instead of a half-written page.
func (r *Renderer) Page(w http.ResponseWriter, code int, page string, data any) error {
	t, ok := r.pages[page]
	if !ok {
		return fmt.Errorf("unknown page %q", page)
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout.html", data); err != nil {
		return fmt.Errorf("execute %s: %w", page, err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_, err := buf.WriteTo(w)
	return err
}

// Fragment renders a single named template block (for HTMX partial responses).
func (r *Renderer) Fragment(w http.ResponseWriter, code int, page, block string, data any) error {
	t, ok := r.pages[page]
	if !ok {
		return fmt.Errorf("unknown page %q", page)
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, block, data); err != nil {
		return fmt.Errorf("execute %s/%s: %w", page, block, err)
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(code)
	_, err := buf.WriteTo(w)
	return err
}

// View answers with the fragment for HTMX requests and with the full page otherwise.
func (r *Renderer) View(w http.ResponseWriter, req *http.Request, page, block string, data any) error {
	w.Header().Add("Vary", "HX-Request")
	if req.Header.Get("HX-Request") == "true" {
		return r.Fragment(w, http.StatusOK, page, block, data)
	}
	return r.Page(w, http.StatusOK, page, data)
}

// StatusLabel is presentation-only: the DB stores codes, the UI shows Russian text.
func StatusLabel(s domain.EquipmentStatus) string {
	switch s {
	case domain.StatusOperational:
		return "Исправно"
	case domain.StatusNeedsService:
		return "Требует обслуживания"
	case domain.StatusInRepair:
		return "В ремонте"
	case domain.StatusDecommissioned:
		return "Списано"
	}
	return string(s)
}

var priorityLabels = map[domain.TicketPriority]string{
	domain.PriorityLow:    "Низкий",
	domain.PriorityMedium: "Средний",
	domain.PriorityHigh:   "Высокий",
}

var ticketStatusLabels = map[domain.TicketStatus]string{
	domain.TicketNew:        "Новая",
	domain.TicketInProgress: "В работе",
	domain.TicketClosed:     "Закрыта",
}

var eventLabels = map[domain.EventKind]string{
	domain.EventCommissioned:    "Ввод в эксплуатацию",
	domain.EventSoftwareChanged: "Смена ПО",
	domain.EventFailureReported: "Сообщено о неисправности",
	domain.EventRepairStarted:   "Ремонт начат",
	domain.EventRepairFinished:  "Ремонт завершён",
	domain.EventDecommissioned:  "Списано",
}

func PriorityLabel(p domain.TicketPriority) string {
	return label(priorityLabels, p)
}

func TicketStatusLabel(s domain.TicketStatus) string {
	return label(ticketStatusLabels, s)
}

func EventLabel(k domain.EventKind) string {
	return label(eventLabels, k)
}

func label[K ~string](m map[K]string, k K) string {
	if l, ok := m[k]; ok {
		return l
	}
	return string(k)
}

func Percent(part, total int) int {
	if total == 0 {
		return 0
	}
	return part * 100 / total
}
