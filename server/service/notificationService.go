package service

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"hammond/db"
	"hammond/models"

	"github.com/wneessen/go-mail"
)

// Notifications are not sent in the night.
const firstNotificationHour = 8

// The addresses come only from the environment: users must not be able to make
// the server send requests where they like.
type notificationConfig struct {
	ntfyURL, ntfyToken string
	webhookURL         string
	smtpHost, smtpFrom string
	smtpPort           int
	smtpUser, smtpPass string
}

func getNotificationConfig() notificationConfig {
	env := func(name string) string { return strings.TrimSpace(os.Getenv(name)) }
	port, err := strconv.Atoi(env("SMTP_PORT"))
	if err != nil {
		port = 587
	}
	return notificationConfig{
		ntfyURL:    strings.TrimRight(env("NTFY_URL"), "/"),
		ntfyToken:  env("NTFY_TOKEN"),
		webhookURL: env("NOTIFY_WEBHOOK_URL"),
		smtpHost:   env("SMTP_HOST"),
		smtpPort:   port,
		smtpUser:   env("SMTP_USERNAME"),
		smtpPass:   os.Getenv("SMTP_PASSWORD"),
		smtpFrom:   env("SMTP_FROM"),
	}
}

func (c notificationConfig) emailEnabled() bool { return c.smtpHost != "" && c.smtpFrom != "" }

var (
	ntfyTopic     = regexp.MustCompile(`^[-_A-Za-z0-9]{0,64}$`)
	errNtfyTopic  = errors.New("invalid ntfy topic")
	errNoChannels = errors.New("no notification channel is on")
)

func GetNotificationSettings(userId string) (*models.NotificationSettings, error) {
	user, err := db.GetUserById(userId)
	if err != nil {
		return nil, err
	}
	cfg := getNotificationConfig()
	pushKey, _, err := pushKeys()
	if err != nil {
		return nil, err
	}
	return &models.NotificationSettings{
		PushKey:        pushKey,
		Email:          user.NotifyEmail,
		NtfyTopic:      user.NtfyTopic,
		EmailAvailable: cfg.emailEnabled(),
		NtfyURL:        cfg.ntfyURL,
	}, nil
}

func UpdateNotificationSettings(userId string, model models.NotificationSettings) error {
	if !ntfyTopic.MatchString(model.NtfyTopic) {
		return errNtfyTopic
	}
	user, err := db.GetUserById(userId)
	if err != nil {
		return err
	}
	user.NotifyEmail, user.NtfyTopic, user.NotifyLanguage = model.Email, model.NtfyTopic, model.Language
	return db.UpdateUser(user)
}

type channel struct {
	target string // identifies it in the notices
	send   func(title, message string) error
}

func userChannels(cfg notificationConfig, user db.User) ([]channel, error) {
	channels, err := pushChannels(user.ID)
	if cfg.ntfyURL != "" && user.NtfyTopic != "" {
		channels = append(channels, channel{user.ID + " ntfy", func(title, message string) error {
			return postJSON(cfg.ntfyURL, cfg.ntfyToken, map[string]any{"topic": user.NtfyTopic, "title": title, "message": message, "tags": []string{"car"}})
		}})
	}
	if cfg.emailEnabled() && user.NotifyEmail {
		channels = append(channels, channel{user.ID + " email", func(title, message string) error {
			return sendEmail(cfg, user.Email, title, message)
		}})
	}
	return channels, err
}

func SendTestNotification(userId string) error {
	user, err := db.GetUserById(userId)
	if err != nil {
		return err
	}
	channels, err := userChannels(getNotificationConfig(), *user)
	if err != nil {
		return err
	}
	if len(channels) == 0 {
		return errNoChannels
	}
	var errs []error
	for _, channel := range channels {
		errs = append(errs, channel.send("Hammond", textsFor(*user).test))
	}
	return errors.Join(errs...)
}

// NotifyReminders tells each user once when a reminder is due soon and once
// when it is overdue. What could not be sent is tried again at the next run.
func NotifyReminders(now time.Time) {
	if now.Hour() < firstNotificationHour {
		return
	}
	if err := notifyReminders(getNotificationConfig()); err != nil {
		log.Printf("notifications: %v", err)
	}
}

func notifyReminders(cfg notificationConfig) error {
	users, err := db.GetAllUsers()
	if err != nil {
		return err
	}
	for _, user := range *users {
		channels, err := userChannels(cfg, user)
		if err != nil {
			return err
		}
		if user.IsDisabled || len(channels) == 0 {
			continue
		}
		vehicles, err := GetUserVehicles(user.ID)
		if err != nil {
			return err
		}
		for _, channel := range channels {
			notify(channel.target, *vehicles, func(due []models.ReminderModel) error {
				return channel.send(textsFor(user).title, reminderMessage(user, due))
			})
		}
	}
	if cfg.webhookURL != "" {
		vehicles, err := db.GetAllVehicles("")
		if err != nil {
			return err
		}
		notify("webhook", *vehicles, func(due []models.ReminderModel) error {
			return postJSON(cfg.webhookURL, "", map[string]any{"event": "reminders", "reminders": due})
		})
	}
	return db.DeleteOldReminderNotices()
}

func notify(target string, vehicles []db.Vehicle, send func([]models.ReminderModel) error) {
	due, err := notNotified(target, vehicles)
	if err == nil && len(due) > 0 {
		err = send(due)
		for i := 0; err == nil && i < len(due); i++ {
			err = db.SaveReminderNotice(db.ReminderNotice{ReminderID: due[i].ID, Target: target, Sent: noticeOf(due[i])})
		}
	}
	if err != nil {
		log.Printf("notifications: %s: %v", target, err)
	}
}

func notNotified(target string, vehicles []db.Vehicle) (due []models.ReminderModel, err error) {
	active := slices.DeleteFunc(slices.Clone(vehicles), func(v db.Vehicle) bool { return v.IsArchived })
	reminders, err := GetReminders(active)
	if err != nil {
		return nil, err
	}
	for _, reminder := range reminders {
		if reminder.Status != models.ReminderSoon && reminder.Status != models.ReminderOverdue {
			continue
		}
		sent, err := db.GetReminderNotice(reminder.ID, target)
		if err != nil {
			return nil, err
		}
		if sent != noticeOf(reminder) {
			due = append(due, reminder)
		}
	}
	return due, nil
}

func noticeOf(r models.ReminderModel) string {
	return fmt.Sprintf("%s %s %d", r.Status, r.DueDate, r.DueOdo)
}

func reminderMessage(user db.User, reminders []models.ReminderModel) string {
	texts := textsFor(user)
	lines := make([]string, 0, len(reminders))
	for _, r := range reminders {
		status := texts.soon
		if r.Status == models.ReminderOverdue {
			status = texts.overdue
		}
		parts := []string{status}
		if date, err := time.Parse(models.DayLayout, r.DueDate); err == nil {
			parts = append(parts, date.Format(goDateLayout(user.DateFormat)))
		}
		if r.DueOdo > 0 {
			parts = append(parts, fmt.Sprintf("%d %s", r.DueOdo, distanceUnits[user.DistanceUnit]))
		}
		lines = append(lines, fmt.Sprintf("%s (%s): %s", r.Title, r.VehicleName, strings.Join(parts, ", ")))
	}
	return strings.Join(lines, "\n")
}

var distanceUnits = map[db.DistanceUnit]string{db.MILES: "mi", db.KILOMETERS: "km"}

func goDateLayout(format string) string {
	if format == "" {
		return models.DayLayout
	}
	return strings.NewReplacer("dd", "02", "MM", "01", "yyyy", "2006").Replace(format)
}

type notificationTexts struct{ title, overdue, soon, test string }

func textsFor(user db.User) notificationTexts {
	for _, language := range []string{user.Language, user.NotifyLanguage} {
		if texts, ok := notificationLanguages[strings.ToLower(language)]; ok {
			return texts
		}
	}
	return notificationLanguages["en"]
}

var notificationLanguages = map[string]notificationTexts{
	"en": {"Vehicle reminders", "overdue", "due soon", "Notifications work."},
	"da": {"Påmindelser om køretøjer", "forfalden", "forfalder snart", "Notifikationerne virker."},
	"de": {"Fahrzeug-Erinnerungen", "überfällig", "bald fällig", "Die Benachrichtigungen funktionieren."},
	"es": {"Recordatorios de vehículos", "vencido", "vence pronto", "Las notificaciones funcionan."},
	"fr": {"Échéances des véhicules", "en retard", "à faire bientôt", "Les notifications fonctionnent."},
	"hu": {"Járműemlékeztetők", "lejárt", "hamarosan esedékes", "Az értesítések működnek."},
	"it": {"Scadenze dei veicoli", "scaduta", "in scadenza", "Le notifiche funzionano."},
	"pl": {"Przypomnienia o pojazdach", "po terminie", "wkrótce termin", "Powiadomienia działają."},
	"sl": {"Opomniki za vozila", "zapadlo", "kmalu zapade", "Obvestila delujejo."},
	"zh": {"车辆提醒", "已过期", "即将到期", "通知功能正常。"},
}

var notificationClient = &http.Client{Timeout: 15 * time.Second}

func postJSON(url, token string, body any) error {
	data, err := json.Marshal(body)
	if err != nil {
		return err
	}
	request, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := notificationClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode >= 300 {
		return fmt.Errorf("%s answered %s", request.URL.Host, response.Status)
	}
	return nil
}

func sendEmail(cfg notificationConfig, to, subject, text string) error {
	message := mail.NewMsg()
	if err := errors.Join(message.From(cfg.smtpFrom), message.To(to)); err != nil {
		return err
	}
	message.Subject(subject)
	message.SetBodyString(mail.TypeTextPlain, text)

	options := []mail.Option{mail.WithPort(cfg.smtpPort), mail.WithTimeout(15 * time.Second), mail.WithTLSPolicy(mail.TLSOpportunistic)}
	if cfg.smtpPort == 465 {
		options = append(options, mail.WithSSL())
	}
	if cfg.smtpUser != "" {
		options = append(options, mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover), mail.WithUsername(cfg.smtpUser), mail.WithPassword(cfg.smtpPass))
	}
	client, err := mail.NewClient(cfg.smtpHost, options...)
	if err != nil {
		return err
	}
	return client.DialAndSend(message)
}
