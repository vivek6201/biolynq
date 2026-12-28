package email

import (
	"bytes"
	"context"
	"embed"
	"fmt"
	"html/template"
)

//go:embed templates/*.html
var templateFS embed.FS

// Sender is the high-level application interface consumed by services.
// It renders HTML templates and delegates delivery to any swappable Provider.
type Sender interface {
	Send(ctx context.Context, msg Message) error
	SendOTP(ctx context.Context, to, code string, ttlMinutes int) error
	SendEmailVerification(ctx context.Context, to, verifyURL, code string, ttlMinutes int) error
	SendWelcome(ctx context.Context, to, displayName, dashboardURL string) error
	SendPasswordChanged(ctx context.Context, to, displayName, settingsURL string) error
	SendPasswordReset(ctx context.Context, to, resetURL, code string, ttlMinutes int) error
}

// Mailer implements Sender on top of any swappable Provider using embedded HTML templates.
type Mailer struct {
	provider  Provider
	templates map[string]*template.Template
}

// NewMailer parses all embedded email templates and wraps a Provider.
func NewMailer(provider Provider) *Mailer {
	names := []string{"otp", "verify_email", "welcome", "password_changed", "reset_password"}
	tmpls := make(map[string]*template.Template, len(names))
	for _, name := range names {
		t := template.Must(
			template.ParseFS(templateFS, "templates/layout.html", "templates/"+name+".html"),
		)
		tmpls[name] = t
	}
	return &Mailer{
		provider:  provider,
		templates: tmpls,
	}
}

func (m *Mailer) render(name string, data any) (string, error) {
	t, ok := m.templates[name]
	if !ok {
		return "", fmt.Errorf("email template %q not found", name)
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "layout", data); err != nil {
		return "", fmt.Errorf("render email template %q: %w", name, err)
	}
	return buf.String(), nil
}

func (m *Mailer) Send(ctx context.Context, msg Message) error {
	return m.provider.Send(ctx, msg)
}

func (m *Mailer) SendOTP(ctx context.Context, to, code string, ttlMinutes int) error {
	subject := fmt.Sprintf("Your BioLynq sign-in code: %s", code)
	body, err := m.render("otp", struct {
		Subject    string
		Code       string
		TTLMinutes int
	}{
		Subject:    subject,
		Code:       code,
		TTLMinutes: ttlMinutes,
	})
	if err != nil {
		return err
	}
	text := fmt.Sprintf(
		"Your BioLynq sign-in code is %s.\n\nIt expires in %d minutes. If you didn't request this, you can safely ignore this email.",
		code,
		ttlMinutes,
	)
	return m.provider.Send(ctx, Message{
		From:    FromNoReply,
		To:      to,
		Subject: subject,
		HTML:    body,
		Text:    text,
	})
}

func (m *Mailer) SendEmailVerification(ctx context.Context, to, verifyURL, code string, ttlMinutes int) error {
	subject := "Verify your BioLynq email address"
	body, err := m.render("verify_email", struct {
		Subject    string
		Code       string
		VerifyURL  string
		TTLMinutes int
	}{
		Subject:    subject,
		Code:       code,
		VerifyURL:  verifyURL,
		TTLMinutes: ttlMinutes,
	})
	if err != nil {
		return err
	}
	text := fmt.Sprintf(
		"Welcome to BioLynq!\n\nVerify your email using this code: %s\nOr open: %s\n\nThis link and code expire in %d minutes.",
		code,
		verifyURL,
		ttlMinutes,
	)
	return m.provider.Send(ctx, Message{
		From:    FromNoReply,
		To:      to,
		Subject: subject,
		HTML:    body,
		Text:    text,
	})
}

func (m *Mailer) SendWelcome(ctx context.Context, to, displayName, dashboardURL string) error {
	subject := "Welcome to BioLynq"
	body, err := m.render("welcome", struct {
		Subject      string
		DisplayName  string
		DashboardURL string
	}{
		Subject:      subject,
		DisplayName:  displayName,
		DashboardURL: dashboardURL,
	})
	if err != nil {
		return err
	}
	text := fmt.Sprintf(
		"Welcome to BioLynq%s!\n\nYour account is ready. Open Creator Studio: %s",
		func() string {
			if displayName != "" {
				return ", " + displayName
			}
			return ""
		}(),
		dashboardURL,
	)
	return m.provider.Send(ctx, Message{
		From:    FromOnboarding,
		To:      to,
		Subject: subject,
		HTML:    body,
		Text:    text,
	})
}

func (m *Mailer) SendPasswordChanged(ctx context.Context, to, displayName, settingsURL string) error {
	subject := "Your BioLynq password was changed"
	body, err := m.render("password_changed", struct {
		Subject     string
		DisplayName string
		SettingsURL string
	}{
		Subject:     subject,
		DisplayName: displayName,
		SettingsURL: settingsURL,
	})
	if err != nil {
		return err
	}
	text := fmt.Sprintf(
		"Your BioLynq password was changed and all other active device sessions were signed out.\n\nIf you didn't make this change, review your security settings: %s",
		settingsURL,
	)
	return m.provider.Send(ctx, Message{
		From:    FromNoReply,
		To:      to,
		Subject: subject,
		HTML:    body,
		Text:    text,
	})
}

func (m *Mailer) SendPasswordReset(ctx context.Context, to, resetURL, code string, ttlMinutes int) error {
	subject := "Reset your BioLynq password"
	body, err := m.render("reset_password", struct {
		Subject    string
		Code       string
		ResetURL   string
		TTLMinutes int
	}{
		Subject:    subject,
		Code:       code,
		ResetURL:   resetURL,
		TTLMinutes: ttlMinutes,
	})
	if err != nil {
		return err
	}
	text := fmt.Sprintf(
		"Reset your BioLynq password using this code: %s\nOr open: %s\n\nThis link and code expire in %d minutes.",
		code,
		resetURL,
		ttlMinutes,
	)
	return m.provider.Send(ctx, Message{
		From:    FromNoReply,
		To:      to,
		Subject: subject,
		HTML:    body,
		Text:    text,
	})
}
