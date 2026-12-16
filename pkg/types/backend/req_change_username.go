package backend

type ReqChangeUsername struct {
	Password    string `json:"password" binding:"required,min=6,max=30"`
	NewUsername string `json:"new_username" binding:"required,alphanum,min=2,max=32"`
}
