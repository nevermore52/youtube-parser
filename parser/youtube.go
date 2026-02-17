package parser

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"youtube-parser/models"
)

type YouTubeParser struct {
	APIKey     string
	HTTPClient *http.Client
}

func NewYouTubeParser(apiKey string) *YouTubeParser {
	return &YouTubeParser{
		APIKey:     apiKey,
		HTTPClient: &http.Client{},
	}
}

type SearchResponse struct {
	Items []struct {
		Snippet struct {
			ChannelID    string `json:"channelId"`
			ChannelTitle string `json:"channelTitle"`
			Title        string `json:"title"`
			Description  string `json:"description"`
		} `json:"snippet"`
	} `json:"items"`
	NextPageToken string `json:"nextPageToken"`
}

type ChannelResponse struct {
	Items []struct {
		ID      string `json:"id"`
		Snippet struct {
			Title       string `json:"title"`
			Description string `json:"description"`
			Country     string `json:"country"`
		} `json:"snippet"`
		Statistics struct {
			SubscriberCount string `json:"subscriberCount"`
			VideoCount      string `json:"videoCount"`
		} `json:"statistics"`
	} `json:"items"`
}

func (p *YouTubeParser) SearchChannels(keywords []string, maxResults int) ([]string, error) {
	query := strings.Join(keywords, " ")
	channelIDs := make(map[string]bool)
	pageToken := ""

	for len(channelIDs) < maxResults {
		apiURL := fmt.Sprintf(
			"https://www.googleapis.com/youtube/v3/search?part=snippet&type=channel&q=%s&maxResults=50&key=%s",
			url.QueryEscape(query),
			p.APIKey,
		)

		if pageToken != "" {
			apiURL += "&pageToken=" + pageToken
		}

		resp, err := p.HTTPClient.Get(apiURL)
		if err != nil {
			return nil, fmt.Errorf("search request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
		}

		var searchResp SearchResponse
		if err := json.NewDecoder(resp.Body).Decode(&searchResp); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		for _, item := range searchResp.Items {
			if item.Snippet.ChannelID != "" {
				channelIDs[item.Snippet.ChannelID] = true
			}
		}

		if searchResp.NextPageToken == "" {
			break
		}
		pageToken = searchResp.NextPageToken
	}

	result := make([]string, 0, len(channelIDs))
	for id := range channelIDs {
		result = append(result, id)
	}
	return result, nil
}

func (p *YouTubeParser) GetChannelDetails(channelID string) (*models.Channel, error) {
	apiURL := fmt.Sprintf(
		"https://www.googleapis.com/youtube/v3/channels?part=snippet,statistics&id=%s&key=%s",
		channelID,
		p.APIKey,
	)

	resp, err := p.HTTPClient.Get(apiURL)
	if err != nil {
		return nil, fmt.Errorf("channel request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("API error: %s - %s", resp.Status, string(body))
	}

	var channelResp ChannelResponse
	if err := json.NewDecoder(resp.Body).Decode(&channelResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(channelResp.Items) == 0 {
		return nil, fmt.Errorf("channel not found: %s", channelID)
	}

	item := channelResp.Items[0]
	var subCount, videoCount int64
	fmt.Sscanf(item.Statistics.SubscriberCount, "%d", &subCount)
	fmt.Sscanf(item.Statistics.VideoCount, "%d", &videoCount)

	return &models.Channel{
		ChannelID:       item.ID,
		ChannelName:     item.Snippet.Title,
		ChannelURL:      fmt.Sprintf("https://www.youtube.com/channel/%s", item.ID),
		Description:     item.Snippet.Description,
		SubscriberCount: subCount,
		VideoCount:      videoCount,
		Country:         item.Snippet.Country,
	}, nil
}

func (p *YouTubeParser) ExtractContacts(description string) *models.Contact {
	contact := &models.Contact{}

	emailRegex := regexp.MustCompile(`[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}`)
	emails := emailRegex.FindAllString(description, -1)
	if len(emails) > 0 {
		contact.Email = strings.Join(emails, ", ")
	}

	twitterRegex := regexp.MustCompile(`(?:twitter\.com/|x\.com/)([a-zA-Z0-9_]+)`)
	if matches := twitterRegex.FindStringSubmatch(description); len(matches) > 1 {
		contact.Twitter = "https://twitter.com/" + matches[1]
	}

	instagramRegex := regexp.MustCompile(`(?:instagram\.com/)([a-zA-Z0-9_.]+)`)
	if matches := instagramRegex.FindStringSubmatch(description); len(matches) > 1 {
		contact.Instagram = "https://instagram.com/" + matches[1]
	}

	facebookRegex := regexp.MustCompile(`(?:facebook\.com/)([a-zA-Z0-9.]+)`)
	if matches := facebookRegex.FindStringSubmatch(description); len(matches) > 1 {
		contact.Facebook = "https://facebook.com/" + matches[1]
	}

	telegramRegex := regexp.MustCompile(`(?:t\.me/|telegram\.me/)([a-zA-Z0-9_]+)`)
	if matches := telegramRegex.FindStringSubmatch(description); len(matches) > 1 {
		contact.Telegram = "https://t.me/" + matches[1]
	}

	urlRegex := regexp.MustCompile(`https?://[^\s<>"{}|\\^` + "`" + `\[\]]+`)
	urls := urlRegex.FindAllString(description, -1)
	var otherLinks []string
	for _, u := range urls {
		if !strings.Contains(u, "youtube.com") &&
			!strings.Contains(u, "twitter.com") &&
			!strings.Contains(u, "x.com") &&
			!strings.Contains(u, "instagram.com") &&
			!strings.Contains(u, "facebook.com") &&
			!strings.Contains(u, "t.me") &&
			!strings.Contains(u, "telegram.me") {
			otherLinks = append(otherLinks, u)
		}
	}
	if len(otherLinks) > 0 {
		contact.OtherLinks = strings.Join(otherLinks, ", ")
		if len(otherLinks) > 0 && contact.Website == "" {
			contact.Website = otherLinks[0]
		}
	}

	return contact
}
