package task

type NewClient struct {
	Name    string `json:"name"`
	Surname string `json:"surname"`
}

type GetClient struct {
	Id int `json:"id"`
}

type NewOrder struct {
	ClientId int `json:"client_id"`
}

type GetOrder struct {
	Id int `json:"id"`
}
