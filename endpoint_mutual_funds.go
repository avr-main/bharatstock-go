package bharatstock

type MutualFundsService struct {
	client *Client
}

func (mfs *MutualFundsService) getClient() *Client {
	if mfs == nil {
		return nil
	}
	return mfs.client
}
