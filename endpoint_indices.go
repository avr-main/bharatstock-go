package bharatstock

type IndicesService struct {
	client *Client
}

func (is *IndicesService) getClient() *Client {
	if is == nil {
		return nil
	}
	return is.client
}
