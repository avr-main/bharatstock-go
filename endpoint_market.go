package bharatstock

type MarketService struct {
	client *Client
}

func (ms *MarketService) getClient() *Client {
	if ms == nil {
		return nil
	}
	return ms.client
}
