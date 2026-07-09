package speedtest

// {
//     "type": "result",
//     "timestamp": "2026-07-07T15:35:12Z",
//     "ping": {
//         "jitter": 0.274,
//         "latency": 1.581,
//         "low": 1.399,
//         "high": 1.884
//     },
//     "download": {
//         "bandwidth": 308314168,
//         "bytes": 1995239744,
//         "elapsed": 6507,
//         "latency": {
//             "iqm": 0.915,
//             "low": 0.653,
//             "high": 192.308,
//             "jitter": 3.136
//         }
//     },
//     "upload": {
//         "bandwidth": 429566658,
//         "bytes": 1551543469,
//         "elapsed": 3613,
//         "latency": {
//             "iqm": 24.954,
//             "low": 2.068,
//             "high": 28.933,
//             "jitter": 3.413
//         }
//     },
//     "packetLoss": 0,
//     "isp": "Community Fibre Limited",
//     "interface": {
//         "internalIp": "192.168.1.3",
//         "name": "eth4",
//         "macAddr": "6C:6E:07:0B:94:FB",
//         "isVpn": false,
//         "externalIp": "178.255.93.241"
//     },
//     "server": {
//         "id": 30690,
//         "host": "speedtest.thn.lon.network.as201838.net",
//         "port": 8080,
//         "name": "Community Fibre Limited",
//         "location": "London",
//         "country": "United Kingdom",
//         "ip": "93.113.26.250"
//     },
//     "result": {
//         "id": "a36d4950-a35f-4d16-8428-dc66d1db46d4",
//         "url": "https://www.speedtest.net/result/c/a36d4950-a35f-4d16-8428-dc66d1db46d4",
//         "persisted": true
//     }
// }

type Output struct {
	Type       string    `json:"type,omitempty"`
	Timestamp  string    `json:"timestamp,omitempty"`
	Ping       Ping      `json:"ping,omitempty"`
	Download   Download  `json:"download,omitempty"`
	Upload     Upload    `json:"upload,omitempty"`
	PacketLoss int       `json:"packetLoss,omitempty"`
	Isp        string    `json:"isp,omitempty"`
	Interface  Interface `json:"interface,omitempty"`
	Server     Server    `json:"server,omitempty"`
	Result     Result    `json:"result,omitempty"`
}

type Ping struct {
	Jitter  float64 `json:"jitter,omitempty"`
	Latency float64 `json:"latency,omitempty"`
	Low     float64 `json:"low,omitempty"`
	High    float64 `json:"high,omitempty"`
}

type Latency struct {
	Iqm    float64 `json:"iqm,omitempty"`
	Low    float64 `json:"low,omitempty"`
	High   float64 `json:"high,omitempty"`
	Jitter float64 `json:"jitter,omitempty"`
}

type Download struct {
	Bandwidth int     `json:"bandwidth,omitempty"`
	Bytes     int     `json:"bytes,omitempty"`
	Elapsed   int     `json:"elapsed,omitempty"`
	Latency   Latency `json:"latency,omitempty"`
}

type Upload struct {
	Bandwidth int     `json:"bandwidth,omitempty"`
	Bytes     int     `json:"bytes,omitempty"`
	Elapsed   int     `json:"elapsed,omitempty"`
	Latency   Latency `json:"latency,omitempty"`
}

type Interface struct {
	InternalIp string `json:"internalIp,omitempty"`
	Name       string `json:"name,omitempty"`
	MacAddr    string `json:"macAddr,omitempty"`
	IsVpn      bool   `json:"isVpn,omitempty"`
	ExternalIp string `json:"externalIp,omitempty"`
}

type Server struct {
	Id       int    `json:"id,omitempty"`
	Host     string `json:"host,omitempty"`
	Port     int    `json:"port,omitempty"`
	Name     string `json:"name,omitempty"`
	Location string `json:"location,omitempty"`
	Country  string `json:"country,omitempty"`
	Ip       string `json:"ip,omitempty"`
}

type Result struct {
	Id        string `json:"id,omitempty"`
	Url       string `json:"url,omitempty"`
	Persisted bool   `json:"persisted,omitempty"`
}
