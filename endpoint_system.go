package bharatstock

type SystemService struct {
	client *Client
}

func (ss *SystemService) getClient() *Client {
	if ss == nil {
		return nil
	}
	return ss.client
}
