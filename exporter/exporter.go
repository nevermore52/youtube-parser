package exporter

import (
	"fmt"
	"os"
	"strings"

	"github.com/xuri/excelize/v2"
	"youtube-parser/models"
)

type Exporter struct{}

func New() *Exporter {
	return &Exporter{}
}

func (e *Exporter) ExportToTXT(channels []models.ChannelWithContacts, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	for _, ch := range channels {
		file.WriteString(fmt.Sprintf("=== %s ===\n", ch.Channel.ChannelName))
		file.WriteString(fmt.Sprintf("URL: %s\n", ch.Channel.ChannelURL))
		file.WriteString(fmt.Sprintf("Подписчики: %d\n", ch.Channel.SubscriberCount))
		file.WriteString(fmt.Sprintf("Видео: %d\n", ch.Channel.VideoCount))
		if ch.Channel.Country != "" {
			file.WriteString(fmt.Sprintf("Страна: %s\n", ch.Channel.Country))
		}

		for _, contact := range ch.Contacts {
			if contact.Email != "" {
				file.WriteString(fmt.Sprintf("Email: %s\n", contact.Email))
			}
			if contact.Website != "" {
				file.WriteString(fmt.Sprintf("Сайт: %s\n", contact.Website))
			}
			if contact.Twitter != "" {
				file.WriteString(fmt.Sprintf("Twitter: %s\n", contact.Twitter))
			}
			if contact.Instagram != "" {
				file.WriteString(fmt.Sprintf("Instagram: %s\n", contact.Instagram))
			}
			if contact.Facebook != "" {
				file.WriteString(fmt.Sprintf("Facebook: %s\n", contact.Facebook))
			}
			if contact.Telegram != "" {
				file.WriteString(fmt.Sprintf("Telegram: %s\n", contact.Telegram))
			}
			if contact.OtherLinks != "" {
				file.WriteString(fmt.Sprintf("Другие ссылки: %s\n", contact.OtherLinks))
			}
		}
		file.WriteString("\n")
	}

	return nil
}

func (e *Exporter) ExportToExcel(channels []models.ChannelWithContacts, filename string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Каналы"
	index, err := f.NewSheet(sheetName)
	if err != nil {
		return fmt.Errorf("failed to create sheet: %w", err)
	}
	f.SetActiveSheet(index)
	f.DeleteSheet("Sheet1")

	headers := []string{
		"Название канала", "URL канала", "Подписчики", "Видео", "Страна",
		"Email", "Сайт", "Twitter", "Instagram", "Facebook", "Telegram", "Другие ссылки",
	}

	for i, header := range headers {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		f.SetCellValue(sheetName, cell, header)
	}

	style, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Color: []string{"#CCCCCC"}, Pattern: 1},
	})
	f.SetRowStyle(sheetName, 1, 1, style)

	row := 2
	for _, ch := range channels {
		emails := []string{}
		websites := []string{}
		twitters := []string{}
		instagrams := []string{}
		facebooks := []string{}
		telegrams := []string{}
		otherLinks := []string{}

		for _, contact := range ch.Contacts {
			if contact.Email != "" {
				emails = append(emails, contact.Email)
			}
			if contact.Website != "" {
				websites = append(websites, contact.Website)
			}
			if contact.Twitter != "" {
				twitters = append(twitters, contact.Twitter)
			}
			if contact.Instagram != "" {
				instagrams = append(instagrams, contact.Instagram)
			}
			if contact.Facebook != "" {
				facebooks = append(facebooks, contact.Facebook)
			}
			if contact.Telegram != "" {
				telegrams = append(telegrams, contact.Telegram)
			}
			if contact.OtherLinks != "" {
				otherLinks = append(otherLinks, contact.OtherLinks)
			}
		}

		data := []interface{}{
			ch.Channel.ChannelName,
			ch.Channel.ChannelURL,
			ch.Channel.SubscriberCount,
			ch.Channel.VideoCount,
			ch.Channel.Country,
			strings.Join(emails, "; "),
			strings.Join(websites, "; "),
			strings.Join(twitters, "; "),
			strings.Join(instagrams, "; "),
			strings.Join(facebooks, "; "),
			strings.Join(telegrams, "; "),
			strings.Join(otherLinks, "; "),
		}

		for i, value := range data {
			cell, _ := excelize.CoordinatesToCellName(i+1, row)
			f.SetCellValue(sheetName, cell, value)
		}
		row++
	}

	for i := range headers {
		col, _ := excelize.ColumnNumberToName(i + 1)
		f.SetColWidth(sheetName, col, col, 20)
	}

	if err := f.SaveAs(filename); err != nil {
		return fmt.Errorf("failed to save excel file: %w", err)
	}

	return nil
}

func (e *Exporter) ExportEmailsOnly(channels []models.ChannelWithContacts, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer file.Close()

	emailSet := make(map[string]bool)
	for _, ch := range channels {
		for _, contact := range ch.Contacts {
			if contact.Email != "" {
				emails := strings.Split(contact.Email, ", ")
				for _, email := range emails {
					email = strings.TrimSpace(email)
					if email != "" && !emailSet[email] {
						emailSet[email] = true
						file.WriteString(email + "\n")
					}
				}
			}
		}
	}

	return nil
}
