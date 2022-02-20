package mailjet

import (
	"golang.org/x/text/language"
)

type MailjetTemplateInfo struct {
	Language   language.Tag
	TemplateID int64
}

type MailjetTemplate struct {
	Info []MailjetTemplateInfo
}

var RegisterTemplate MailjetTemplate = MailjetTemplate{
	Info: []MailjetTemplateInfo{
		{Language: language.Spanish, TemplateID: 2956938},
		{Language: language.English, TemplateID: 2956938},
	},
}

var registerTemplateMatcher = language.NewMatcher(RegisterTemplate.GetAcceptedLanguages())

func (t *MailjetTemplate) GetAcceptedLanguages() []language.Tag {
	arr := []language.Tag{}
	for index := range t.Info {
		if t.Info != nil && t.Info[index].Language.String() != "" {
			arr = append(arr, t.Info[index].Language)
		}
	}
	return arr
}

func (t *MailjetTemplate) FindTemplateInfo(lan language.Tag) (bool, MailjetTemplateInfo) {

	info := MailjetTemplateInfo{Language: language.English, TemplateID: 0}
	_, _, c := registerTemplateMatcher.Match(lan)

	if t.Info != nil && len(t.Info) > 0 {
		info = t.Info[0]
	}

	if c == language.No || c == language.Low {
		return false, info
	}

	for index := range t.Info {
		if lan.String() == t.Info[index].Language.String() {
			info = t.Info[index]
			break
		}
	}

	return true, info
}

// func GetRegisterTemplate(
// 	fromEmail string, fromName string, registerData server.RegisterData,
// 	info MailjetTemplateInfo) mailjet.MessagesV31 {
// 	messageInfo := mailjet.InfoMessagesV31{
// 		From:             &mailjet.RecipientV31{Email: fromEmail, Name: fromName},
// 		To:               &mailjet.RecipientsV31{mailjet.RecipientV31{Email: registerData.EmailAddress}},
// 		TemplateID:       info.TemplateID,
// 		TemplateLanguage: true,
// 		Variables: map[string]interface{}{
// 			"name":              registerData.FirstName,
// 			"appName":           registerData.AppName,
// 			"confirmation_link": registerData.ConfirmationLink,
// 		},
// 	}
// 	return mailjet.MessagesV31{Info: []mailjet.InfoMessagesV31{messageInfo}}
// }

// func (t * MailjetTemplate) GetNewTemplate() MailjetTemplate {
// 	messagesInfo := []mailjet.InfoMessagesV31{
// 		mailjet.InfoMessagesV31{
// 			From: &mailjet.RecipientV31{
// 				Email: "admin@barcos.co",
// 				Name:  "Admin",
// 			},
// 			To: &mailjet.RecipientsV31{
// 				mailjet.RecipientV31{
// 					Email: "helmer@barcos.co",
// 					Name:  "Helmer Luis",
// 				},
// 			},
// 			Subject:  "Greetings from Mailjet.",
// 			TextPart: "My first Mailjet email",
// 			HTMLPart: "<h3>Dear passenger 1, welcome to <a href='https://www.mailjet.com/'>Mailjet</a>!</h3><br />May the delivery force be with you!",
// 			CustomID: "AppGettingStartedTest",
// 		},
// 	}
// 	messages := mailjet.MessagesV31{Info: messagesInfo}

// }
