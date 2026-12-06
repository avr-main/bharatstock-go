package bharatstock

type DealsService struct {
	client *Client
}

func (ds *DealsService) getClient() *Client {
	if ds == nil {
		return nil
	}
	return ds.client
}
