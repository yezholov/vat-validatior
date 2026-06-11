package notify

import (
	"fmt"
	"log"
	"net/mail"
	"net/smtp"
	"strings"
)

type EmailSender interface {
	SendValidationSuccess(email, vatNumber string) error
	SendValidationFailureFinal(email, vatNumber string) error
	SendAdminMagicLink(email, link string) error
}

type LoggerEmailSender struct{}

func NewLoggerEmailSender() *LoggerEmailSender {
	return &LoggerEmailSender{}
}

func (s *LoggerEmailSender) SendValidationSuccess(email, vatNumber string) error {
	log.Printf("Email(success): to=%s vat=%s link=/%s", email, vatNumber, vatNumber)
	return nil
}

func (s *LoggerEmailSender) SendValidationFailureFinal(email, vatNumber string) error {
	log.Printf("Email(failure-final): to=%s vat=%s message=VIES major outage", email, vatNumber)
	return nil
}

func (s *LoggerEmailSender) SendAdminMagicLink(email, link string) error {
	log.Printf("Email(admin-magic-link): to=%s link=%s", email, link)
	return nil
}

type SMTPEmailSender struct {
	host         string
	port         string
	username     string
	password     string
	from         string
	fromName     string
	frontendBase string
}

func NewSMTPEmailSender(host, port, username, password, from, fromName, frontendBase string) *SMTPEmailSender {
	return &SMTPEmailSender{
		host:         host,
		port:         port,
		username:     username,
		password:     password,
		from:         from,
		fromName:     fromName,
		frontendBase: strings.TrimRight(frontendBase, "/"),
	}
}

func (s *SMTPEmailSender) SendValidationSuccess(email, vatNumber string) error {
	link := fmt.Sprintf("%s/%s", s.frontendBase, vatNumber)
	subject := "VAT validation completed"
	body := buildValidationReadyHTML(link)
	return s.sendHTML(email, subject, body)
}

func (s *SMTPEmailSender) SendValidationFailureFinal(email, vatNumber string) error {
	link := fmt.Sprintf("%s/%s", s.frontendBase, vatNumber)
	subject := "VAT validation delayed"
	body := buildValidationDelayedHTML(link)
	return s.sendHTML(email, subject, body)
}

func (s *SMTPEmailSender) SendAdminMagicLink(email, link string) error {
	subject := "Admin sign-in link"
	body := buildAdminMagicLinkHTML(link)
	return s.sendHTML(email, subject, body)
}

func (s *SMTPEmailSender) send(to, subject, body string) error {
	addr := fmt.Sprintf("%s:%s", s.host, s.port)
	fromHeader := s.from
	if strings.TrimSpace(s.fromName) != "" {
		fromHeader = (&mail.Address{Name: s.fromName, Address: s.from}).String()
	}
	msg := []byte(
		fmt.Sprintf("From: %s\r\n", fromHeader) +
			fmt.Sprintf("To: %s\r\n", to) +
			fmt.Sprintf("Subject: %s\r\n", subject) +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/plain; charset=\"UTF-8\"\r\n\r\n" +
			body,
	)

	auth := smtp.PlainAuth("", s.username, s.password, s.host)
	if err := smtp.SendMail(addr, auth, s.from, []string{to}, msg); err != nil {
		return fmt.Errorf("failed to send smtp email: %w", err)
	}
	return nil
}

func (s *SMTPEmailSender) sendHTML(to, subject, html string) error {
	addr := fmt.Sprintf("%s:%s", s.host, s.port)
	fromHeader := s.from
	if strings.TrimSpace(s.fromName) != "" {
		fromHeader = (&mail.Address{Name: s.fromName, Address: s.from}).String()
	}
	msg := []byte(
		fmt.Sprintf("From: %s\r\n", fromHeader) +
			fmt.Sprintf("To: %s\r\n", to) +
			fmt.Sprintf("Subject: %s\r\n", subject) +
			"MIME-Version: 1.0\r\n" +
			"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n" +
			html,
	)

	auth := smtp.PlainAuth("", s.username, s.password, s.host)
	if err := smtp.SendMail(addr, auth, s.from, []string{to}, msg); err != nil {
		return fmt.Errorf("failed to send smtp email: %w", err)
	}
	return nil
}

func buildAdminMagicLinkHTML(link string) string {
	template := "<!doctype html><html lang=\"und\" dir=\"auto\" xmlns=\"http://www.w3.org/1999/xhtml\" xmlns:v=\"urn:schemas-microsoft-com:vml\" xmlns:o=\"urn:schemas-microsoft-com:office:office\"><head><title></title><!--[if !mso]><!--><meta http-equiv=\"X-UA-Compatible\" content=\"IE=edge\" /><!--<![endif]--><meta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><style type=\"text/css\">#outlook a{padding:0;}body{margin:0;padding:0;-webkit-text-size-adjust:100%%;-ms-text-size-adjust:100%%;}table,td{border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;}img{border:0;height:auto;line-height:100%%;outline:none;text-decoration:none;-ms-interpolation-mode:bicubic;}p{display:block;margin:13px 0;}</style><!--[if mso]><noscript><xml><o:OfficeDocumentSettings><o:AllowPNG/><o:PixelsPerInch>96</o:PixelsPerInch></o:OfficeDocumentSettings></xml></noscript><![endif]--><!--[if lte mso 11]><style type=\"text/css\">.mj-outlook-group-fix { width:100%% !important; }</style><![endif]--><style type=\"text/css\">@media only screen and (min-width:480px){.mj-column-per-100{width:100%% !important;max-width:100%%;}}</style><style media=\"screen and (min-width:480px)\">.moz-text-html .mj-column-per-100{width:100%% !important;max-width:100%%;}</style><style type=\"text/css\">.glass-card{border:1px solid #e4e4e7 !important;border-radius:24px !important;}.button-shadow{box-shadow:0 4px 12px rgba(69,155,230,0.25) !important;}</style></head><body style=\"word-spacing:normal;background-color:#f4f4f5;\"><div aria-roledescription=\"email\" role=\"article\" lang=\"und\" dir=\"auto\" style=\"word-spacing:normal;background-color:#f4f4f5;\"><!--[if mso | IE]><table align=\"center\" border=\"0\" cellpadding=\"0\" cellspacing=\"0\" class=\"\" role=\"presentation\" style=\"width:600px;\" width=\"600\"><tr><td style=\"line-height:0px;font-size:0px;mso-line-height-rule:exactly;\"><![endif]--><div style=\"margin:0px auto;max-width:600px;border-radius:12px;\"><table align=\"center\" border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" style=\"width:100%%;\"><tbody><tr><td style=\"direction:ltr;font-size:0px;padding:40px 20px;text-align:center;\"><!--[if mso | IE]><table role=\"presentation\" border=\"0\" cellpadding=\"0\" cellspacing=\"0\"><tr><td class=\"glass-card-outlook\" style=\"vertical-align:top;width:560px;\"><![endif]--><div class=\"mj-column-per-100 mj-outlook-group-fix glass-card\" style=\"font-size:0px;text-align:left;direction:ltr;display:inline-block;vertical-align:top;width:100%%;\"><table border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" width=\"100%%\"><tbody><tr><td style=\"background-color:#ffffff;vertical-align:top;padding:32px;border-radius:22px;\"><table border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" width=\"100%%\"><tbody><tr><td align=\"left\" style=\"font-size:0px;padding:10px 25px;padding-bottom:12px;word-break:break-word;\"><div style=\"font-family:Inter, system-ui, sans-serif;font-size:18px;font-weight:700;letter-spacing:-0.025em;line-height:24px;text-align:left;color:#18181b;\">EU Vat Validator</div></td></tr><tr><td align=\"left\" style=\"font-size:0px;padding:10px 25px;padding-bottom:12px;word-break:break-word;\"><div style=\"font-family:Inter, system-ui, sans-serif;font-size:24px;font-weight:700;letter-spacing:-0.025em;line-height:24px;text-align:left;color:#18181b;\">One-time login link</div></td></tr><tr><td align=\"left\" style=\"font-size:0px;padding:10px 25px;padding-bottom:24px;word-break:break-word;\"><div style=\"font-family:Inter, system-ui, sans-serif;font-size:16px;line-height:24px;text-align:left;color:#71717a;\">Click the button below to sign in to your admin dashboard. This link is only valid for 15 minutes.</div></td></tr><tr><td align=\"center\" style=\"font-size:0px;padding:10px 25px;word-break:break-word;\"><table border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" style=\"border-collapse:separate;line-height:100%%;\"><tbody><tr><td align=\"center\" bgcolor=\"#459BE6\" role=\"presentation\" style=\"border:none;border-radius:12px;cursor:auto;mso-padding-alt:14px 24px;background:#459BE6;\" valign=\"middle\"><a href=\"__LINK__\" class=\"button-shadow\" style=\"display:inline-block;background:#459BE6;color:white;font-family:Inter, system-ui, sans-serif;font-size:13px;font-weight:600;line-height:120%%;margin:0;text-decoration:none;text-transform:none;padding:14px 24px;mso-padding-alt:0px;border-radius:12px;\">Sign In Automatically</a></td></tr></tbody></table></td></tr><tr><td align=\"left\" style=\"font-size:0px;padding:10px 25px 0 25px;word-break:break-word;\"><div style=\"font-family:Inter, system-ui, sans-serif;font-size:12px;line-height:18px;text-align:left;color:#94a3b8;\">Button not working? Use the link below:</div></td></tr><tr><td align=\"left\" style=\"font-size:0px;padding:5px 25px 0 25px;word-break:break-word;\"><div style=\"font-family:monospace;font-size:12px;line-height:24px;text-align:left;text-decoration:underline;color:#459BE6;\"><a href=\"__LINK__\">__LINK__</a></div></td></tr><tr><td align=\"left\" style=\"font-size:0px;padding:10px 25px;padding-top:20px;word-break:break-word;\"><div style=\"font-family:Inter, system-ui, sans-serif;font-size:12px;line-height:24px;text-align:left;color:#a1a1aa;\">If you didn't request this, you can safely ignore this email.</div></td></tr></tbody></table></td></tr></tbody></table></div><!--[if mso | IE]></td></tr></table><![endif]--></td></tr></tbody></table></div><!--[if mso | IE]></td></tr></table><![endif]--></div></body></html>"
	return strings.ReplaceAll(template, "__LINK__", link)
}

func buildValidationReadyHTML(link string) string {
	template := "<!doctype html><html lang=\"und\" dir=\"auto\" xmlns=\"http://www.w3.org/1999/xhtml\"><head><title></title><meta http-equiv=\"X-UA-Compatible\" content=\"IE=edge\" /><meta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><style type=\"text/css\">#outlook a{padding:0;}body{margin:0;padding:0;-webkit-text-size-adjust:100%%;-ms-text-size-adjust:100%%;}table,td{border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;}.glass-card{border:1px solid #e4e4e7 !important;border-radius:24px !important;}.button-shadow{box-shadow:0 4px 12px rgba(69,155,230,0.25) !important;}</style></head><body style=\"word-spacing:normal;background-color:#f4f4f5;\"><div style=\"background-color:#f4f4f5;padding:40px 0;\"><div style=\"margin:0px auto;max-width:600px;\"><table align=\"center\" border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" style=\"width:100%%;\"><tbody><tr><td style=\"padding:20px;\"><div class=\"glass-card\" style=\"background-color:#ffffff;border-radius:24px;overflow:hidden;\"><table border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" width=\"100%%\"><tr><td style=\"padding:40px;\"><div style=\"font-family:Inter, system-ui, sans-serif;font-size:18px;font-weight:700;letter-spacing:-0.025em;line-height:24px;text-align:left;color:#18181b;padding:10px 0;\">EU Vat Validator</div><div style=\"font-family:Inter, system-ui, sans-serif;font-size:24px;font-weight:700;letter-spacing:-0.025em;line-height:24px;text-align:left;color:#18181b;padding:10px 0;padding-bottom:12px;word-break:break-word;\">VAT validation ready</div><div style=\"font-family:Inter, sans-serif;font-size:16px;line-height:24px;color:#71717a;padding:10px 0;\">Your VAT validation has been completed successfully. You can now access the full report including company details and verification status.</div><div style=\"margin-left:auto;margin-right:auto;border:none;border-radius:12px;cursor:auto;mso-padding-alt:14px 24px;background:#459BE6;width:200px;\"><a href=\"__LINK__\" class=\"button-shadow\" style=\"display:block;padding:14px 32px;font-family:Inter, sans-serif;font-size:14px;font-weight:600;color:white;text-decoration:none;text-align:center;\">Open Result</a></div><div style=\"padding-top:24px;\"><div style=\"font-family:Inter, sans-serif;font-size:12px;color:#94a3b8;margin-bottom:8px;\">Button not working? Use the link below:</div><div style=\"font-family:monospace;font-size:12px;word-break:break-all;color:#459BE6;text-decoration:underline;\"><a href=\"__LINK__\">__LINK__</a></div></div></td></tr></table></div></td></tr></tbody></table></div></div></body></html>"
	return strings.ReplaceAll(template, "__LINK__", link)
}

func buildValidationDelayedHTML(link string) string {
	template := "<!doctype html><html lang=\"und\" dir=\"auto\" xmlns=\"http://www.w3.org/1999/xhtml\"><head><title></title><meta http-equiv=\"X-UA-Compatible\" content=\"IE=edge\" /><meta http-equiv=\"Content-Type\" content=\"text/html; charset=UTF-8\" /><meta name=\"viewport\" content=\"width=device-width, initial-scale=1\" /><style type=\"text/css\">#outlook a{padding:0;}body{margin:0;padding:0;-webkit-text-size-adjust:100%%;-ms-text-size-adjust:100%%;}table,td{border-collapse:collapse;mso-table-lspace:0pt;mso-table-rspace:0pt;}.glass-card{border:1px solid #e4e4e7 !important;border-radius:24px !important;}.button-shadow{box-shadow:0 4px 12px rgba(24,24,27,0.1) !important;}</style></head><body style=\"word-spacing:normal;background-color:#f4f4f5;\"><div style=\"background-color:#f4f4f5;padding:40px 0;\"><div style=\"margin:0px auto;max-width:600px;\"><table align=\"center\" border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" style=\"width:100%%;\"><tbody><tr><td style=\"padding:20px;\"><div class=\"glass-card\" style=\"background-color:#ffffff;border-radius:24px;overflow:hidden;\"><table border=\"0\" cellpadding=\"0\" cellspacing=\"0\" role=\"presentation\" width=\"100%%\"><tr><td style=\"padding:40px;\"><div style=\"font-family:Inter, system-ui, sans-serif;font-size:18px;font-weight:700;letter-spacing:-0.025em;line-height:24px;text-align:left;color:#18181b;padding:10px 0;\">EU Vat Validator</div><div style=\"font-family:Inter, system-ui, sans-serif;font-size:24px;font-weight:700;letter-spacing:-0.025em;line-height:24px;text-align:left;color:#18181b;padding:10px 0;padding-bottom:12px;word-break:break-word;\">Validation delayed</div><div style=\"font-family:Inter, sans-serif;font-size:16px;line-height:24px;color:#71717a;padding:10px 0;\">We tried multiple times, but the EU VIES service is currently experiencing a major outage. Please try checking your VAT number manually tomorrow.</div><div style=\"margin-left:auto;margin-right:auto;border:none;border-radius:12px;cursor:auto;mso-padding-alt:14px 24px;background:#459BE6;width:150px;\"><a href=\"__LINK__\" class=\"button-shadow\" style=\"display:block;padding:14px 32px;font-family:Inter, sans-serif;font-size:12px;font-weight:600;color:white;text-decoration:none;text-align:center;\">Check Status</a></div><div style=\"padding-top:24px;\"><div style=\"font-family:Inter, sans-serif;font-size:12px;color:#94a3b8;margin-bottom:8px;\">Button not working? Use the link below:</div><div style=\"font-family:monospace;font-size:12px;word-break:break-all;color:#459BE6;text-decoration:underline;\"><a href=\"__LINK__\">__LINK__</a></div></div></td></tr></table></div></td></tr></tbody></table></div></div></body></html>"
	return strings.ReplaceAll(template, "__LINK__", link)
}
