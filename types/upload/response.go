package upload

type Response struct {
	HashKeyID string `json:"hash_key_id"`
	Resultid  int64  `json:"resultid"`
	Date      string `json:"date"`
	Time      string `json:"time"`
	Rating    int    `json:"rating"`
}
