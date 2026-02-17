package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	"youtube-parser/config"
	"youtube-parser/exporter"
	"youtube-parser/models"
	"youtube-parser/parser"

	"github.com/spf13/cobra"
)

var (
	keywords   []string
	maxResults int
	outputFile string
	outputType string
	emailsOnly bool
)

func main() {
	rootCmd := &cobra.Command{
		Use:   "youtube-parser",
		Short: "Парсер контактов YouTube каналов",
		Long:  "Инструмент для поиска YouTube каналов по ключевым словам и извлечения контактной информации (email, соцсети)",
	}

	searchCmd := &cobra.Command{
		Use:   "search",
		Short: "Поиск каналов по ключевым словам",
		RunE:  runSearch,
	}

	searchCmd.Flags().StringSliceVarP(&keywords, "keywords", "k", []string{}, "Ключевые слова для поиска (обязательно)")
	searchCmd.Flags().IntVarP(&maxResults, "max", "m", 50, "Максимальное количество каналов")
	searchCmd.Flags().StringVarP(&outputFile, "output", "o", "channels", "Имя выходного файла (без расширения)")
	searchCmd.MarkFlagRequired("keywords")

	exportCmd := &cobra.Command{
		Use:   "export",
		Short: "Экспорт данных в файл",
		RunE:  runExport,
	}

	exportCmd.Flags().StringVarP(&outputFile, "output", "o", "channels", "Имя выходного файла (без расширения)")
	exportCmd.Flags().StringVarP(&outputType, "type", "t", "excel", "Тип файла: excel, txt")
	exportCmd.Flags().BoolVarP(&emailsOnly, "emails-only", "e", false, "Экспортировать только email адреса")

	rootCmd.AddCommand(searchCmd, exportCmd)

	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func runSearch(cmd *cobra.Command, args []string) error {
	cfg := config.Load()

	if cfg.YouTubeAPIKey == "" {
		return fmt.Errorf("YOUTUBE_API_KEY не установлен. Проверьте .env файл")
	}

	ytParser := parser.NewYouTubeParser(cfg.YouTubeAPIKey)
	exp := exporter.New()

	fmt.Printf("Поиск каналов по ключевым словам: %s\n", strings.Join(keywords, ", "))
	fmt.Printf("Максимум каналов: %d\n", maxResults)

	channelIDs, err := ytParser.SearchChannels(keywords, maxResults)
	if err != nil {
		return fmt.Errorf("ошибка поиска: %w", err)
	}

	fmt.Printf("Найдено каналов: %d\n", len(channelIDs))

	var results []models.ChannelWithContacts
	emailsFound := 0

	for i, channelID := range channelIDs {
		fmt.Printf("\rОбработка канала %d/%d...", i+1, len(channelIDs))

		channel, err := ytParser.GetChannelDetails(channelID)
		if err != nil {
			fmt.Printf("\nОшибка получения данных канала %s: %v\n", channelID, err)
			continue
		}

		contact := ytParser.ExtractContacts(channel.Description)
		if contact.Email != "" {
			emailsFound++
		}

		results = append(results, models.ChannelWithContacts{
			Channel:  *channel,
			Contacts: []models.Contact{*contact},
		})

		time.Sleep(100 * time.Millisecond)
	}

	fmt.Printf("\n\nГотово!\n")
	fmt.Printf("Обработано каналов: %d\n", len(results))
	fmt.Printf("Найдено email: %d\n", emailsFound)

	// Сохраняем в Excel
	filename := outputFile + ".xlsx"
	if err := exp.ExportToExcel(results, filename); err != nil {
		return fmt.Errorf("ошибка сохранения: %w", err)
	}
	fmt.Printf("Результаты сохранены в %s\n", filename)

	// Сохраняем только email в отдельный файл
	if emailsFound > 0 {
		emailFile := outputFile + "_emails.txt"
		if err := exp.ExportEmailsOnly(results, emailFile); err != nil {
			return fmt.Errorf("ошибка сохранения email: %w", err)
		}
		fmt.Printf("Email адреса сохранены в %s\n", emailFile)
	}

	return nil
}

func runExport(cmd *cobra.Command, args []string) error {
	fmt.Println("Команда export не нужна - результаты сохраняются автоматически после search")
	return nil
}
