package mailjet

import (
	"log"
	"os"

	"gitlab.com/barcos.co/gocore/logger"
)

type MailjetConfigs struct {
	apiKey    string
	apiSecret string
}

var mailjetConfigs *MailjetConfigs

const (
	MAILJET_API_KEY_ENV = "MAILJET_API_KEY"
	MAILJET_SECRET_ENV  = "MAILJET_SECRET"
)

func (s *MailjetConfigs) GetAPIKey() string {
	return s.apiKey
}

func (s *MailjetConfigs) GetAPISecret() string {
	return s.apiSecret
}

func LoadMailjetConfigs() {
	GetMailjetConfigs()
}

func GetMailjetConfigs() MailjetConfigs {
	if mailjetConfigs == nil {
		c := readSystemConfigs()
		mailjetConfigs = &c
		mailjetConfigs.display()
	}
	return *mailjetConfigs
}

func readSystemConfigs() MailjetConfigs {
	apiKey := os.Getenv(MAILJET_API_KEY_ENV)
	apiSecret := os.Getenv(MAILJET_SECRET_ENV)
	return MailjetConfigs{apiKey: apiKey, apiSecret: apiSecret}
}

func (s *MailjetConfigs) display() {
	prefix := "Mailjet Config Read"
	logger.FLogInfof(log.Default().Writer(), prefix, "APIKey    \t\t --> %s \n", s.GetAPIKey())
	logger.FLogInfof(log.Default().Writer(), prefix, "APISecret \t\t --> %s \n\n", s.GetAPISecret())

}
