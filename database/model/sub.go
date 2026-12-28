package model

// SubPref remembers the choices a user made on their subscription page. It is
// keyed by the subscription id — the client name the link carries — so it is
// kept for users that live only on a node as well, and it survives clearing
// the browser's storage.
type SubPref struct {
	SubId string `json:"subId" form:"subId" gorm:"primaryKey;column:sub_id"`
	Lang  string `json:"lang" form:"lang"`
	Theme string `json:"theme" form:"theme"`
}
