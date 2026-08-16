package utils

type Pkt struct {
	Role string  `json:"role"`
	Id 	 string  `json:"id"`
}
type ReadMsg struct {
	FromUserId  string `json:"FromUserId"`
	ToUserId 	string `json:"toUser"`
	Message 	string `json:"message"`
	MsgId		string `json:"messageId"`
}
type WriteMsg struct {
	Role 		string `json:"role"`
	FromUserId  string `json:"FromUserId"`
	ToUserId 	string `json:"toUser"`
	Message 	string `json:"message"`
	MsgId		string `json:"messageId"`
}
type Vcard struct {
	UserId 		string `json:"userId"`
	NickName 	string `json:"nickname"`
}
