package server

type GetRequest struct {
	Id string `json:"id"`
}

type CreateRequest struct {
	Id    string `json:"id"`
	Name  string `json:"name"`
	Image string `json:"image"`
}

type UpdateRequest struct {
	Name  string `json:"name"`
	Image string `json:"image"`
}
