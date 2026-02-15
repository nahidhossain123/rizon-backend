package slack

type Client interface {
	SendMessage(channelID string, message string) error
}
