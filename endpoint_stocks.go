package bharatstock

type StocksService struct {
	client *Client
}

func (ss *StocksService) getClient() *Client {
	if ss == nil {
		return nil
	}
	return ss.client
}
