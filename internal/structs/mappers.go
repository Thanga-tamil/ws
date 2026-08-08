package structs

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
type Closer struct {
	Type 	string `json:"type"`
	UserId 	string `json:"id"`
}
type Vcard struct {
	UserId 		string `json:"userId"`
	NickName 	string `json:"nickname"`
}
