package mailjet

import (
	"fmt"
	"log"
	"strings"

	"github.com/mailjet/mailjet-apiv3-go"
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/interfaces"
	"gitlab.com/barcos.co/gocore/logger"
	"gitlab.com/barcos.co/gocore/models/request"
)

var prefix = "MailjetClient Event"
var optSubject = "Link de Acceso"

type MailjetClient struct {
	configs            MailjetConfigs
	defaultSenderEmail string
	defaultSenderName  string
	mailjetClient      *mailjet.Client
}

func NewMailjetClient() MailjetClient {
	c := MailjetClient{}
	c.configs = GetMailjetConfigs()
	email, name := GetMailjetSender()

	c.defaultSenderEmail = email
	c.defaultSenderName = name
	c.mailjetClient = mailjet.NewMailjetClient(c.configs.GetAPIKey(), c.configs.GetAPISecret())

	return c
}

func (c *MailjetClient) SetMailProviderAPIKey(apikey string) {
	c.configs.apiKey = apikey
}

func (c *MailjetClient) SetMailProviderSecret(secret string) {
	c.configs.apiSecret = secret
}

func (c *MailjetClient) GetDefaultSenderEmail() string {
	return c.defaultSenderEmail
}

func (c *MailjetClient) SetDefaultSenderEmail(sender string) {
	c.defaultSenderEmail = sender
}

func (c *MailjetClient) GetDefaultSenderName() string {
	return c.defaultSenderName
}

func (c *MailjetClient) SetDefaultSenderName(name string) {
	c.defaultSenderName = name
}

func (client *MailjetClient) SendEmail(email string) (bool, errors.Error) {
	return false, errors.NewError(nil)
}

func (client *MailjetClient) SendSMS(number string) (bool, errors.Error) {
	return false, errors.NewError(nil)
}

func (client *MailjetClient) SendIOSPushNotification(deviceId string) (bool, errors.Error) {
	return false, errors.NewError(nil)
}

func (client *MailjetClient) SendVerifyEmail(d request.AuthRegisterMessagingPayload) (bool, errors.Error) {

	sent := false
	someErr := errors.NewError(nil)

	if client.mailjetClient != nil {
		maildata := client.getVerifyTemplate(d.Email, d.FirstName, d.LastName, d.VerificationLink)
		res, err := client.mailjetClient.SendMailV31(maildata)
		if err != nil {
			logger.FLogInfof(log.Default().Writer(), prefix, "%s\n", err.Error())
			someErr.SetInternalServerError(err)
			return sent, someErr
		}
		sent = analizeResponse(res, d.Email)
	}
	return sent, someErr.SetNilError()
}

func (client *MailjetClient) SendOTPEmail(d request.OTPAuthLoginMessagingPayload) (bool, errors.Error) {

	sent := false
	someErr := errors.NewError(nil)

	if client.mailjetClient != nil {
		maildata := client.getOTPTemplate(d.Email, d.FirstName, d.LastName, d.OTPLink)
		res, err := client.mailjetClient.SendMailV31(maildata)
		if err != nil {
			logger.FLogInfof(log.Default().Writer(), prefix, "%s\n", err.Error())
			someErr.SetInternalServerError(err)
			return sent, someErr
		}

		sent = analizeResponse(res, d.Email)
	}
	return sent, someErr.SetNilError()
}

func (client *MailjetClient) SendResetPasswordEmail(
	d request.AuthResetPasswordEmailMessagingPayload) (bool, errors.Error) {

	sent := false
	someErr := errors.NewError(nil)

	if client.mailjetClient != nil {
		maildata := client.getPasswordResetTemplate(d.Email, d.FirstName, d.LastName, d.VerificationLink)
		res, err := client.mailjetClient.SendMailV31(maildata)
		if err != nil {
			logger.FLogInfof(log.Default().Writer(), prefix, "%s\n", err.Error())
			someErr.SetInternalServerError(err)
			return sent, someErr
		}
		sent = analizeResponse(res, d.Email)
	}

	return sent, someErr.SetNilError()
}

func (client *MailjetClient) SetOPTParams(subject string) {
	optSubject = subject
}

func (client *MailjetClient) SendEmailWithTemplate(
	t interfaces.IMessagingServiceTemplate) (bool, errors.Error) {

	var someErr errors.Error
	sent := false

	message := mailjet.InfoMessagesV31{
		From: &mailjet.RecipientV31{
			Email: t.GetSenderEmail(), Name: t.GetSenderName(),
		},
		To: &mailjet.RecipientsV31{
			mailjet.RecipientV31{Email: t.GetReciverEmail(), Name: t.GetReciverName()},
		},
		TemplateID:       t.GetTemplateID(),
		TemplateLanguage: true,
		Subject:          t.GetSubject(),
		Variables:        t.GetVariables(),
	}
	messagesInfo := []mailjet.InfoMessagesV31{}
	messagesInfo = append(messagesInfo, message)
	messages := mailjet.MessagesV31{Info: messagesInfo}
	res, err := client.mailjetClient.SendMailV31(&messages)
	if err != nil {
		logger.FLogInfof(log.Default().Writer(), prefix, "%s\n", err.Error())
		someErr.SetInternalServerError(err)
	} else {
		logger.FLogInfo(log.Default().Writer(), prefix, res.ResultsV31)
	}
	sent = analizeResponse(res, t.GetReciverEmail())
	return sent, someErr.SetNilError()
}

func (client *MailjetClient) getVerifyTemplate(
	email string, name string, lastname string, verifyLink string) *mailjet.MessagesV31 {
	messagesInfo := []mailjet.InfoMessagesV31{{
		From:     client.getFromField(),
		To:       client.getToField(email, name),
		Subject:  "Welcome to the SOS Portal",
		TextPart: "Please complete your registration",
		HTMLPart: fmt.Sprintf("<h3>Dear %s %s, welcome to the SOS Portal by Dataplan!</h3><br />May the shipping force be with you!<br />%s", name, lastname, verifyLink),
	}}
	return &mailjet.MessagesV31{Info: messagesInfo}
}

func (client *MailjetClient) getOTPTemplate(
	email string, name string, lastname string, verifyLink string) *mailjet.MessagesV31 {
	messagesInfo := []mailjet.InfoMessagesV31{{
		From:     client.getFromField(),
		To:       client.getToField(email, name),
		Subject:  optSubject,
		HTMLPart: fmt.Sprintf("<h3>Hola %s %s! <br />Accede con el siguiente link a tu perfil de SCOBA SkinCare Center!</h3><br />%s", name, lastname, verifyLink),
	}}
	return &mailjet.MessagesV31{Info: messagesInfo}
}

func (client *MailjetClient) getPasswordResetTemplate(
	email string, name string, lastname string, resetPasswordLink string) *mailjet.MessagesV31 {
	messagesInfo := []mailjet.InfoMessagesV31{{
		From:     client.getFromField(),
		To:       client.getToField(email, name),
		Subject:  "Reset your password",
		TextPart: "Please complete the password reset",
		HTMLPart: fmt.Sprintf("<h3>Dear %s %s, you can change you password for the SOS Portal by clicking the following link!</h3><br />May the shipping force be with you!<br />%s", name, lastname, resetPasswordLink),
	}}
	return &mailjet.MessagesV31{Info: messagesInfo}
}

func (client *MailjetClient) getFromField() *mailjet.RecipientV31 {
	return &mailjet.RecipientV31{
		Email: client.GetDefaultSenderEmail(),
		Name:  client.GetDefaultSenderName(),
	}
}

func (client *MailjetClient) getToField(email string, name string) *mailjet.RecipientsV31 {
	return &mailjet.RecipientsV31{
		mailjet.RecipientV31{Email: email, Name: name},
	}
}

func analizeResponse(res *mailjet.ResultsV31, email string) bool {
	sent := false
	if res != nil && len(res.ResultsV31) > 0 {
		for index := range res.ResultsV31 {
			status := strings.TrimSpace(res.ResultsV31[index].Status)
			if toArr := res.ResultsV31[index].To; len(toArr) > 0 && status == "success" {
				for index2 := range toArr {
					if toArr[index2].Email == email {
						sent = true
					}
				}
			}
		}
	}

	return sent
}

// func (c *MailjetClient) SendRegisterEmailTo(registerData server.RegisterData) bool {
// 	sent := false
// 	_, info := RegisterTemplate.FindTemplateInfo(registerData.Lenguage)

// 	if c.mailjetClient != nil {
// 		template := GetRegisterTemplate(c.GetDefaultSenderEmail(), c.GetDefaultSenderName(), registerData, info)
// 		res, err := c.mailjetClient.SendMailV31(&template)
// 		if err != nil {
// 			log.Println(err.Error())
// 			return false
// 		}

// 		if res != nil && len(res.ResultsV31) > 0 {
// 			for index := range res.ResultsV31 {
// 				status := strings.TrimSpace(res.ResultsV31[index].Status)
// 				if toArr := res.ResultsV31[index].To; len(toArr) > 0 && status == "success" {
// 					for index2 := range toArr {
// 						if toArr[index2].Email == registerData.EmailAddress {
// 							sent = true
// 						}
// 					}
// 				}
// 			}
// 		}

// 	}

// 	return sent

// }
