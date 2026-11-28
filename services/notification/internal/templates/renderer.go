package templates

import (
	"errors"
	"fmt"
	"strings"
	"sync"
)

var (
	ErrTemplateNotFound = errors.New("notification template not found")
	ErrInvalidTemplate  = errors.New("invalid notification template")
)

type Template struct {
	Name    string
	Subject string
	Body    string
}

type Rendered struct {
	Subject string
	Body    string
}

type Engine struct {
	mu        sync.RWMutex
	templates map[string]Template
}

func NewEngine() *Engine {
	return &Engine{
		templates: make(map[string]Template),
	}
}

func (e *Engine) Register(t Template) error {
	name := strings.TrimSpace(t.Name)
	body := strings.TrimSpace(t.Body)
	if name == "" {
		return fmt.Errorf("%w: template name is required", ErrInvalidTemplate)
	}
	if body == "" {
		return fmt.Errorf("%w: template body is required", ErrInvalidTemplate)
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	e.templates[name] = Template{
		Name:    name,
		Subject: strings.TrimSpace(t.Subject),
		Body:    t.Body,
	}
	return nil
}

func (e *Engine) Render(name string, vars map[string]string) (Rendered, error) {
	key := strings.TrimSpace(name)
	if key == "" {
		return Rendered{}, fmt.Errorf("%w: template name is required", ErrInvalidTemplate)
	}

	e.mu.RLock()
	t, ok := e.templates[key]
	e.mu.RUnlock()
	if !ok {
		return Rendered{}, fmt.Errorf("%w: %s", ErrTemplateNotFound, key)
	}

	subject := applyVars(t.Subject, vars)
	body := applyVars(t.Body, vars)
	if strings.TrimSpace(body) == "" {
		return Rendered{}, fmt.Errorf("%w: rendered body is empty", ErrInvalidTemplate)
	}

	return Rendered{
		Subject: subject,
		Body:    body,
	}, nil
}

func applyVars(raw string, vars map[string]string) string {
	out := raw
	for k, v := range vars {
		placeholder := "{{" + strings.TrimSpace(k) + "}}"
		if placeholder != "{{}}" {
			out = strings.ReplaceAll(out, placeholder, v)
		}
	}
	return out
}