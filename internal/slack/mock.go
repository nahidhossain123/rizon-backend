package slack

type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (m *MockClient) SendMessage(channelID string, message string) error {
	println("Sending message to channel:", channelID)
	println("Message:", message)
	return nil
}
