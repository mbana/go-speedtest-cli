package upload

// NewRequest - minimal constructor for Request struct, which is used to encode JSON for upload results.
// Example:
//
//	{
//	    "serverid": 30690,
//	    "location": {
//	        "latitude": 51.531629186491436,
//	        "longitude": 0.04485907914954402
//	    },
//	    "ispName": "CFL",
//	    "ping": 0.8,
//	    "upload": 4118217,
//	    "download": 3778803,
//	    "hash": "2b80a64d2dcc4b6fa1d2035c0de15198",
//	    "clientip": "178.255.93.241"
//	}
func NewRequest() *Request {
	return &Request{
		Location: Location{
			Latitude:  0.0,
			Longitude: 0.0,
		},
		IspName:  "",
		Ping:     0.0,
		Upload:   0,
		Download: 0,
		Hash:     "",
		Clientip: "",
	}
}

// Request - encodes such JSON into a struct.
// Example:
//
//	{
//	  "app": {
//	    "sdk": {
//	      "commit": "a36027299986af441deb58cd730f432fcad58871",
//	      "version": "3.1.1"
//	    }
//	  },
//	  "serverid": 30690,
//	  "testmethod": "wss,xhrs,xhrs",
//	  "source": "speedtestnet-react",
//	  "configs": {
//	    "engine": "js",
//	    "remoteDebugging": false,
//	    "maxDisplayServers": 20,
//	    "requestWebLocation": true,
//	    "automaticStageProgression": false,
//	    "eventSkipInterval": 2,
//	    "shortTests": false,
//	    "preferredServer": {
//	      "url": "http://speedtest.thn.lon.network.as201838.net:8080/speedtest/upload.php",
//	      "lat": "51.5171",
//	      "lon": "-0.1062",
//	      "distance": 2,
//	      "name": "London",
//	      "country": "United Kingdom",
//	      "cc": "GB",
//	      "sponsor": "Community Fibre Limited",
//	      "id": 30690,
//	      "preferred": 0,
//	      "isp_id": "99489",
//	      "httpsFunctional": 1,
//	      "host": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net:8080",
//	      "force_ping_select": 1,
//	      "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	      "port": 8080,
//	      "version": {
//	        "version": "2.11.5",
//	        "build": "2026-06-04.1737.7d0993d"
//	      },
//	      "capabilities": {
//	        "SERVER_HOST_AUTH": "SERVER_HOST_AUTH",
//	        "UPLOAD_STATS": "UPLOAD_STATS"
//	      },
//	      "externalIp": "178.255.93.241",
//	      "latency": 3.4,
//	      "pings": [
//	        5.4,
//	        4.4,
//	        3.4,
//	        18.5,
//	        3.8
//	      ],
//	      "jitter": 7.95
//	    },
//	    "latency": {
//	      "maxServers": 10
//	    },
//	    "loadedLatency": {
//	      "enabled": true
//	    },
//	    "jsEngine": {
//	      "saveType": "speedtestnet-react",
//	      "saveContentType": "application/json"
//	    },
//	    "connections": {
//	      "selectionMethod": "auto",
//	      "mode": "multi",
//	      "isVpn": false
//	    },
//	    "stagesList": [
//	      "latency",
//	      "download",
//	      "upload",
//	      "save"
//	    ],
//	    "swf": {
//	      "engine": "/engine.swf",
//	      "express": "/expressInstall.swf"
//	    },
//	    "provider": {
//	      "countryCode": "GB",
//	      "ipAddress": "178.255.93.241",
//	      "ispName": "CFL",
//	      "providerName": "CFL",
//	      "providerSource": 0,
//	      "ispId": 99489,
//	      "providerHash": "1eccc7e771e2ed4feeff8021fd94585ffcf8c3d5ba1470f079913b73"
//	    },
//	    "vpnDetected": false,
//	    "serverList": [
//	      {
//	        "url": "http://speedtest.thn.lon.network.as201838.net:8080/speedtest/upload.php",
//	        "lat": "51.5171",
//	        "lon": "-0.1062",
//	        "distance": 2,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "Community Fibre Limited",
//	        "id": 30690,
//	        "preferred": 0,
//	        "isp_id": "99489",
//	        "httpsFunctional": 1,
//	        "host": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net:8080",
//	        "force_ping_select": 1,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedtest.cadence.net.uk:8080/speedtest/upload.php",
//	        "lat": "51.5072",
//	        "lon": "-0.1276",
//	        "distance": 1,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "Voneus Limited",
//	        "id": 38867,
//	        "preferred": 0,
//	        "isp_id": "104896",
//	        "httpsFunctional": 1,
//	        "host": "speedtest.cadence.net.uk.prod.hosts.ooklaserver.net:8080",
//	        "hostname": "speedtest.cadence.net.uk.prod.hosts.ooklaserver.net",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedtest2.networks.bt.com:8080/speedtest/upload.php",
//	        "lat": "51.5072",
//	        "lon": "-0.1276",
//	        "distance": 1,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "BT",
//	        "id": 72004,
//	        "preferred": 0,
//	        "isp_id": "65",
//	        "httpsFunctional": 1,
//	        "host": "speedtest2.networks.bt.com:8080",
//	        "hostname": "speedtest2.networks.bt.com",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedtest.aquiss.net:8080/speedtest/upload.php",
//	        "lat": "51.5072",
//	        "lon": "-0.1276",
//	        "distance": 1,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "Aquiss",
//	        "id": 71838,
//	        "preferred": 0,
//	        "isp_id": "290047",
//	        "httpsFunctional": 1,
//	        "host": "speedtest.aquiss.net:8080",
//	        "hostname": "speedtest.aquiss.net",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedtest.lhr1.uk.as61049.net:8080/speedtest/upload.php",
//	        "lat": "51.5072",
//	        "lon": "-0.1276",
//	        "distance": 1,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "Exascale",
//	        "id": 75083,
//	        "preferred": 0,
//	        "isp_id": "85977",
//	        "httpsFunctional": 1,
//	        "host": "speedtest.lhr1.uk.as61049.net.prod.hosts.ooklaserver.net:8080",
//	        "hostname": "speedtest.lhr1.uk.as61049.net.prod.hosts.ooklaserver.net",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedlon.hyperoptic.com:8080/speedtest/upload.php",
//	        "lat": "51.5074",
//	        "lon": "-0.1278",
//	        "distance": 1,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "Hyperoptic Limited",
//	        "id": 14679,
//	        "preferred": 0,
//	        "isp_id": "114162",
//	        "httpsFunctional": 1,
//	        "host": "speedlon.hyperoptic.com:8080",
//	        "hostname": "speedlon.hyperoptic.com",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedtest.toob.co.uk:8080/speedtest/upload.php",
//	        "lat": "51.5171",
//	        "lon": "-0.1062",
//	        "distance": 2,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "toob Ltd",
//	        "id": 26922,
//	        "preferred": 0,
//	        "isp_id": "181519",
//	        "httpsFunctional": 1,
//	        "host": "speedtest.toob.co.uk:8080",
//	        "hostname": "speedtest.toob.co.uk",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedtest.brsk.co.uk:8080/speedtest/upload.php",
//	        "lat": "51.5171",
//	        "lon": "-0.1062",
//	        "distance": 2,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "BRSK",
//	        "id": 44898,
//	        "preferred": 0,
//	        "isp_id": "258847",
//	        "httpsFunctional": 1,
//	        "host": "speedtest.brsk.co.uk:8080",
//	        "hostname": "speedtest.brsk.co.uk",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://speedtest-1.london.network.as212655.net:8080/speedtest/upload.php",
//	        "lat": "51.5171",
//	        "lon": "-0.1062",
//	        "distance": 2,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "YouFibre",
//	        "id": 55137,
//	        "preferred": 0,
//	        "isp_id": "214812",
//	        "httpsFunctional": 1,
//	        "host": "speedtest-1.london.network.as212655.net:8080",
//	        "hostname": "speedtest-1.london.network.as212655.net",
//	        "port": 8080
//	      },
//	      {
//	        "url": "http://lon.host.speedtest.net:8080/speedtest/upload.php",
//	        "lat": "51.5171",
//	        "lon": "-0.1062",
//	        "distance": 2,
//	        "name": "London",
//	        "country": "United Kingdom",
//	        "cc": "GB",
//	        "sponsor": "Structured Communications",
//	        "id": 11445,
//	        "preferred": 0,
//	        "isp_id": "71424",
//	        "httpsFunctional": 1,
//	        "host": "lon.host.speedtest.net.prod.hosts.ooklaserver.net:8080",
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net",
//	        "port": 8080
//	      }
//	    ],
//	    "server": {
//	      "id": 30690,
//	      "selectionMethod": "auto"
//	    },
//	    "latencyProtocol": "ws",
//	    "downloadProtocol": "xhr",
//	    "uploadProtocol": "xhr",
//	    "host": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	    "port": 8080,
//	    "serverVersion": "2.11.5",
//	    "serverBuild": "2026-06-04.1737.7d0993d"
//	  },
//	  "location": {
//	    "latitude": 51.531505,
//	    "longitude": 0.04517
//	  },
//	  "ispName": "CFL",
//	  "ping": 0.9,
//	  "pings": [
//	    1.5,
//	    2.9,
//	    2.2,
//	    2.1,
//	    1.2,
//	    3.2,
//	    0.9,
//	    1,
//	    1,
//	    1
//	  ],
//	  "jitter": 0.833,
//	  "latency": {
//	    "connectionProtocol": "wss",
//	    "tcp": {
//	      "jitter": 0.833,
//	      "rtt": {
//	        "iqm": 1.48,
//	        "mean": 1.7,
//	        "median": 1.8,
//	        "min": 0.9,
//	        "max": 3.2
//	      },
//	      "count": 10,
//	      "samples": [
//	        1.5,
//	        2.9,
//	        2.2,
//	        2.1,
//	        1.2,
//	        3.2,
//	        0.9,
//	        1,
//	        1,
//	        1
//	      ]
//	    }
//	  },
//	  "guid": "dd7c5f92-9549-412c-864e-c49e066e84b3",
//	  "serverSelectionGuid": "d818abc2-ad30-41ba-a9e6-28083fdd274f",
//	  "serverSelectionMethod": "auto",
//	  "uploadMeasurementMethod": "remote",
//	  "upload": 4423483,
//	  "uploadSpeeds": {
//	    "local": {
//	      "combined": 551731615,
//	      "average": 547643291.6208901,
//	      "mst_66_20": 552321950.5555556,
//	      "mst_66_30": 551731615.3684211,
//	      "mst_75_30": 550337414.7619047,
//	      "superspeed": 553099985.0666667
//	    },
//	    "remote": {
//	      "combined": 552935323,
//	      "average": 548724934.4196607,
//	      "mst_66_20": 553362360.8888888,
//	      "mst_66_30": 552935322.9473684,
//	      "mst_75_30": 551396540.9523809,
//	      "superspeed": 554873746.7342042
//	    }
//	  },
//	  "download": 3560597,
//	  "downloadSpeeds": {
//	    "local": {
//	      "combined": 445074568,
//	      "average": 441642601.1306366,
//	      "mst_66_20": 440588292.2051282,
//	      "mst_66_30": 445074568.2,
//	      "mst_75_30": 442107316.1818182,
//	      "superspeed": 469175610.6666667
//	    }
//	  },
//	  "downloadLatency": {
//	    "tcp": {
//	      "jitter": 87.974,
//	      "rtt": {
//	        "iqm": 4.292,
//	        "mean": 54.705,
//	        "median": 4.6,
//	        "min": 0.8,
//	        "max": 1019.8
//	      },
//	      "count": 266,
//	      "elapsed": 15117.2,
//	      "timestamp": 4332.5999999996275
//	    }
//	  },
//	  "uploadLatency": {
//	    "tcp": {
//	      "jitter": 3.284,
//	      "rtt": {
//	        "iqm": 16.467,
//	        "mean": 16.316,
//	        "median": 16.6,
//	        "min": 0.9,
//	        "max": 34.9
//	      },
//	      "count": 908,
//	      "elapsed": 14995.1,
//	      "timestamp": 20744
//	    }
//	  },
//	  "servers": {
//	    "download": [
//	      {
//	        "id": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net:8080",
//	        "port": 8080,
//	        "serverVersion": "2.11.5",
//	        "serverBuild": "2026-06-04.1737.7d0993d",
//	        "bytes": 7159799,
//	        "sponsor": "Community Fibre Limited",
//	        "name": "London",
//	        "latitude": "51.5171",
//	        "longitude": "-0.1062"
//	      },
//	      {
//	        "id": 55137,
//	        "hostname": "speedtest-1.london.network.as212655.net:8080",
//	        "port": 8080,
//	        "serverVersion": "2.11.1",
//	        "serverBuild": "2024-02-13.1456.91c4f93",
//	        "bytes": 2243493500,
//	        "sponsor": "YouFibre",
//	        "name": "London",
//	        "latitude": "51.5171",
//	        "longitude": "-0.1062"
//	      },
//	      {
//	        "id": 44898,
//	        "hostname": "speedtest.brsk.co.uk:8080",
//	        "port": 8080,
//	        "serverVersion": "2.11.0",
//	        "serverBuild": "2023-11-29.2207.3251a05",
//	        "bytes": 2040591909,
//	        "sponsor": "BRSK",
//	        "name": "London",
//	        "latitude": "51.5171",
//	        "longitude": "-0.1062"
//	      },
//	      {
//	        "id": 11445,
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net:8080",
//	        "port": 8080,
//	        "serverVersion": "2.11.5",
//	        "serverBuild": "2026-06-04.1737.7d0993d",
//	        "bytes": 2333570466,
//	        "sponsor": "Structured Communications",
//	        "name": "London",
//	        "latitude": "51.5171",
//	        "longitude": "-0.1062"
//	      }
//	    ],
//	    "upload": [
//	      {
//	        "id": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net:8080",
//	        "port": 8080,
//	        "serverVersion": "2.11.5",
//	        "serverBuild": "2026-06-04.1737.7d0993d",
//	        "bytes": 8216607168,
//	        "sponsor": "Community Fibre Limited",
//	        "name": "London",
//	        "latitude": "51.5171",
//	        "longitude": "-0.1062"
//	      }
//	    ]
//	  },
//	  "connections": {
//	    "download": [
//	      {
//	        "id": 12,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 933888,
//	        "openedAt": -56.90000000037253,
//	        "readyAt": -14.400000000372529,
//	        "closedAt": 15000.699999999255,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 13,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 55137,
//	        "hostname": "speedtest-1.london.network.as212655.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 626182664,
//	        "openedAt": -56.20000000111759,
//	        "readyAt": -7.100000001490116,
//	        "closedAt": 15001,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 14,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 44898,
//	        "hostname": "speedtest.brsk.co.uk",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 457046827,
//	        "openedAt": -55.80000000074506,
//	        "readyAt": -9.100000001490116,
//	        "closedAt": 15001,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 15,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 11445,
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 509129545,
//	        "openedAt": -55.40000000037253,
//	        "readyAt": -0.30000000074505806,
//	        "closedAt": 15001.099999999627,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 17,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 704512,
//	        "openedAt": 430.19999999925494,
//	        "readyAt": 460.59999999962747,
//	        "closedAt": 15002.5,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 18,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 376832,
//	        "openedAt": 430.2999999988824,
//	        "readyAt": 462.09999999962747,
//	        "closedAt": 15002.5,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 19,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 1130496,
//	        "openedAt": 430.5,
//	        "readyAt": 463,
//	        "closedAt": 15002.5,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 20,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 1081344,
//	        "openedAt": 431.2999999988824,
//	        "readyAt": 661.7999999988824,
//	        "closedAt": 15002.5,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 21,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 30690,
//	        "hostname": "speedtest.thn.lon.network.as201838.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 2932727,
//	        "openedAt": 431.3999999985099,
//	        "readyAt": 663.1999999992549,
//	        "closedAt": 15002.5,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 22,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 55137,
//	        "hostname": "speedtest-1.london.network.as212655.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 252779412,
//	        "openedAt": 431.59999999962747,
//	        "readyAt": 463.59999999962747,
//	        "closedAt": 15002.699999999255,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 23,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 55137,
//	        "hostname": "speedtest-1.london.network.as212655.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 41008981,
//	        "openedAt": 431.7999999988824,
//	        "readyAt": 464.7999999988824,
//	        "closedAt": 15010.699999999255,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 24,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 55137,
//	        "hostname": "speedtest-1.london.network.as212655.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 512582572,
//	        "openedAt": 431.8999999985099,
//	        "readyAt": 465.8999999985099,
//	        "closedAt": 15014.199999999255,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 25,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 55137,
//	        "hostname": "speedtest-1.london.network.as212655.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 521253921,
//	        "openedAt": 432,
//	        "readyAt": 466.59999999962747,
//	        "closedAt": 15020,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 26,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 55137,
//	        "hostname": "speedtest-1.london.network.as212655.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 289685950,
//	        "openedAt": 432.2999999988824,
//	        "readyAt": 469.09999999962747,
//	        "closedAt": 15030.39999999851,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 27,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 44898,
//	        "hostname": "speedtest.brsk.co.uk",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 240405501,
//	        "openedAt": 432.2999999988824,
//	        "readyAt": 469.69999999925494,
//	        "closedAt": 15033.89999999851,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 28,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 44898,
//	        "hostname": "speedtest.brsk.co.uk",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 235123884,
//	        "openedAt": 432.59999999962747,
//	        "readyAt": 470.2999999988824,
//	        "closedAt": 15042.799999998882,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 29,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 44898,
//	        "hostname": "speedtest.brsk.co.uk",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 510880485,
//	        "openedAt": 432.7999999988824,
//	        "readyAt": 473.3999999985099,
//	        "closedAt": 15050.39999999851,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 30,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 44898,
//	        "hostname": "speedtest.brsk.co.uk",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 462125859,
//	        "openedAt": 432.8999999985099,
//	        "readyAt": 472.69999999925494,
//	        "closedAt": 15058.39999999851,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 31,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 44898,
//	        "hostname": "speedtest.brsk.co.uk",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 135009353,
//	        "openedAt": 433.09999999962747,
//	        "readyAt": 485.5,
//	        "closedAt": 15066.599999999627,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 32,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 11445,
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 214389931,
//	        "openedAt": 433.09999999962747,
//	        "readyAt": 484.59999999962747,
//	        "closedAt": 15072.099999999627,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 33,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 11445,
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 370253495,
//	        "openedAt": 433.2999999988824,
//	        "readyAt": 482.8999999985099,
//	        "closedAt": 15077.099999999627,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 34,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 11445,
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 279515632,
//	        "openedAt": 433.3999999985099,
//	        "readyAt": 481.2999999988824,
//	        "closedAt": 15081,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 35,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 11445,
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 550130766,
//	        "openedAt": 433.5,
//	        "readyAt": 486.2999999988824,
//	        "closedAt": 15084.699999999255,
//	        "closedReason": "stopped"
//	      },
//	      {
//	        "id": 36,
//	        "protocol": "xhr",
//	        "isSecure": true,
//	        "serverId": 11445,
//	        "hostname": "lon.host.speedtest.net.prod.hosts.ooklaserver.net",
//	        "port": 8080,
//	        "handlerType": "download",
//	        "bytes": 410151097,
//	        "openedAt": 433.59999999962747,
//	        "readyAt": 487.19999999925494,
//	        "closedAt": 15090.5,
//	        "closedReason": "stopped"
//	      }
//	    ],
//	    "selectionMethod": "auto",
//	    "mode": "multi",
//	    "isVpn": false
//	  },
//	  "hash": "33611709446fd9b4f8fd46853f947b8f",
//	  "clientip": "178.255.93.241",
//	  "serverSelection": {
//	    "closestPingDetails": [
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 55137,
//	        "jitter": 4.8,
//	        "latency": 2.7,
//	        "success": true,
//	        "pings": [
//	          18.5,
//	          4,
//	          3.4,
//	          5.1,
//	          2.7
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 1,
//	          "build": "2024-02-13.1456.91c4f93"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 44898,
//	        "jitter": 4.95,
//	        "latency": 2.9,
//	        "success": true,
//	        "pings": [
//	          19.1,
//	          4,
//	          3.3,
//	          5.1,
//	          2.9
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 0,
//	          "build": "2023-11-29.2207.3251a05"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 11445,
//	        "jitter": 21.6,
//	        "latency": 2.9,
//	        "success": true,
//	        "pings": [
//	          4.1,
//	          6.9,
//	          2.9,
//	          45.4,
//	          8.3
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 5,
//	          "build": "2026-06-04.1737.7d0993d"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 72004,
//	        "jitter": 9.425,
//	        "latency": 3,
//	        "success": true,
//	        "pings": [
//	          3.9,
//	          20.7,
//	          5.5,
//	          7.1,
//	          3
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 5,
//	          "build": "2026-06-04.1737.7d0993d"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 30690,
//	        "jitter": 7.95,
//	        "latency": 3.4,
//	        "success": true,
//	        "pings": [
//	          5.4,
//	          4.4,
//	          3.4,
//	          18.5,
//	          3.8
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 5,
//	          "build": "2026-06-04.1737.7d0993d"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 38867,
//	        "jitter": 4.4,
//	        "latency": 4.3,
//	        "success": true,
//	        "pings": [
//	          5.3,
//	          13.3,
//	          11.2,
//	          4.3,
//	          4.9
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 5,
//	          "build": "2026-06-04.1737.7d0993d"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 26922,
//	        "jitter": 3.775,
//	        "latency": 4.7,
//	        "success": true,
//	        "pings": [
//	          5.3,
//	          12.3,
//	          11.9,
//	          4.7,
//	          5.2
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 0,
//	          "build": "2023-11-29.2207.3251a05"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 75083,
//	        "jitter": 3.725,
//	        "latency": 4.8,
//	        "success": true,
//	        "pings": [
//	          5,
//	          12.1,
//	          11.6,
//	          4.8,
//	          5.3
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 5,
//	          "build": "2026-06-04.1737.7d0993d"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 14679,
//	        "jitter": 3.475,
//	        "latency": 4.8,
//	        "success": true,
//	        "pings": [
//	          5.7,
//	          12,
//	          11.7,
//	          4.8,
//	          5.2
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 1,
//	          "build": "2024-02-13.1456.91c4f93"
//	        }
//	      },
//	      {
//	        "externalIp": "178.255.93.241",
//	        "server": 71838,
//	        "jitter": 3.9,
//	        "latency": 4.9,
//	        "success": true,
//	        "pings": [
//	          5.1,
//	          12.8,
//	          11.8,
//	          5.1,
//	          4.9
//	        ],
//	        "version": {
//	          "major": 2,
//	          "minor": 11,
//	          "patch": 0,
//	          "build": "2023-11-29.2207.3251a05"
//	        }
//	      }
//	    ]
//	  }
//	}
type Request struct {
	App                     App             `json:"app,omitempty"`
	Serverid                int             `json:"serverid,omitempty"`
	Testmethod              string          `json:"testmethod,omitempty"`
	Source                  string          `json:"source,omitempty"`
	Configs                 Configs         `json:"configs,omitempty"`
	Location                Location        `json:"location,omitempty"`
	IspName                 string          `json:"ispName,omitempty"`
	Ping                    float64         `json:"ping,omitempty"`
	Pings                   []float64       `json:"pings,omitempty"`
	Jitter                  float64         `json:"jitter,omitempty"`
	Latency                 Latency         `json:"latency,omitempty"`
	Guid                    string          `json:"guid,omitempty"`
	ServerSelectionGuid     string          `json:"serverSelectionGuid,omitempty"`
	ServerSelectionMethod   string          `json:"serverSelectionMethod,omitempty"`
	UploadMeasurementMethod string          `json:"uploadMeasurementMethod,omitempty"`
	Upload                  int             `json:"upload,omitempty"`
	UploadSpeeds            UploadSpeeds    `json:"uploadSpeeds,omitempty"`
	Download                int             `json:"download,omitempty"`
	DownloadSpeeds          DownloadSpeeds  `json:"downloadSpeeds,omitempty"`
	DownloadLatency         DownloadLatency `json:"downloadLatency,omitempty"`
	UploadLatency           UploadLatency   `json:"uploadLatency,omitempty"`
	Servers                 Servers         `json:"servers,omitempty"`
	Connections             Connections     `json:"connections,omitempty"`
	Hash                    string          `json:"hash,omitempty"`
	Clientip                string          `json:"clientip,omitempty"`
	ServerSelection         ServerSelection `json:"serverSelection,omitempty"`
}

type Sdk struct {
	Commit  string `json:"commit,omitempty"`
	Version string `json:"version,omitempty"`
}

type App struct {
	Sdk Sdk `json:"sdk,omitempty"`
}

type Version struct {
	Version string `json:"version,omitempty"`
	Build   string `json:"build,omitempty"`
}

type Capabilities struct {
	SERVERHOSTAUTH string `json:"SERVER_HOST_AUTH,omitempty"`
	UPLOADSTATS    string `json:"UPLOAD_STATS,omitempty"`
}

type PreferredServer struct {
	Url             string       `json:"url,omitempty"`
	Lat             string       `json:"lat,omitempty"`
	Lon             string       `json:"lon,omitempty"`
	Distance        int          `json:"distance,omitempty"`
	Name            string       `json:"name,omitempty"`
	Country         string       `json:"country,omitempty"`
	Cc              string       `json:"cc,omitempty"`
	Sponsor         string       `json:"sponsor,omitempty"`
	Id              int          `json:"id,omitempty"`
	Preferred       int          `json:"preferred,omitempty"`
	IspId           string       `json:"isp_id,omitempty"`
	HttpsFunctional int          `json:"httpsFunctional,omitempty"`
	Host            string       `json:"host,omitempty"`
	ForcePingSelect int          `json:"force_ping_select,omitempty"`
	Hostname        string       `json:"hostname,omitempty"`
	Port            int          `json:"port,omitempty"`
	Version         Version      `json:"version,omitempty"`
	Capabilities    Capabilities `json:"capabilities,omitempty"`
	ExternalIp      string       `json:"externalIp,omitempty"`
	Latency         float64      `json:"latency,omitempty"`
	Pings           []float64    `json:"pings,omitempty"`
	Jitter          float64      `json:"jitter,omitempty"`
}

type Latency struct {
	MaxServers int `json:"maxServers,omitempty"`
}

type LoadedLatency struct {
	Enabled bool `json:"enabled,omitempty"`
}

type JsEngine struct {
	SaveType        string `json:"saveType,omitempty"`
	SaveContentType string `json:"saveContentType,omitempty"`
}

type Connections struct {
	SelectionMethod string `json:"selectionMethod,omitempty"`
	Mode            string `json:"mode,omitempty"`
	IsVpn           bool   `json:"isVpn,omitempty"`
}

type Swf struct {
	Engine  string `json:"engine,omitempty"`
	Express string `json:"express,omitempty"`
}

type Provider struct {
	CountryCode    string `json:"countryCode,omitempty"`
	IpAddress      string `json:"ipAddress,omitempty"`
	IspName        string `json:"ispName,omitempty"`
	ProviderName   string `json:"providerName,omitempty"`
	ProviderSource int    `json:"providerSource,omitempty"`
	IspId          int    `json:"ispId,omitempty"`
	ProviderHash   string `json:"providerHash,omitempty"`
}

type ServerList struct {
	Url             string `json:"url,omitempty"`
	Lat             string `json:"lat,omitempty"`
	Lon             string `json:"lon,omitempty"`
	Distance        int    `json:"distance,omitempty"`
	Name            string `json:"name,omitempty"`
	Country         string `json:"country,omitempty"`
	Cc              string `json:"cc,omitempty"`
	Sponsor         string `json:"sponsor,omitempty"`
	Id              int    `json:"id,omitempty"`
	Preferred       int    `json:"preferred,omitempty"`
	IspId           string `json:"isp_id,omitempty"`
	HttpsFunctional int    `json:"httpsFunctional,omitempty"`
	Host            string `json:"host,omitempty"`
	ForcePingSelect int    `json:"force_ping_select,omitempty"`
	Hostname        string `json:"hostname,omitempty"`
	Port            int    `json:"port,omitempty"`
}

type Server struct {
	Id              int    `json:"id,omitempty"`
	SelectionMethod string `json:"selectionMethod,omitempty"`
}

type Configs struct {
	Engine                    string          `json:"engine,omitempty"`
	RemoteDebugging           bool            `json:"remoteDebugging,omitempty"`
	MaxDisplayServers         int             `json:"maxDisplayServers,omitempty"`
	RequestWebLocation        bool            `json:"requestWebLocation,omitempty"`
	AutomaticStageProgression bool            `json:"automaticStageProgression,omitempty"`
	EventSkipInterval         int             `json:"eventSkipInterval,omitempty"`
	ShortTests                bool            `json:"shortTests,omitempty"`
	PreferredServer           PreferredServer `json:"preferredServer,omitempty"`
	Latency                   Latency         `json:"latency,omitempty"`
	LoadedLatency             LoadedLatency   `json:"loadedLatency,omitempty"`
	JsEngine                  JsEngine        `json:"jsEngine,omitempty"`
	Connections               Connections     `json:"connections,omitempty"`
	StagesList                []string        `json:"stagesList,omitempty"`
	Swf                       Swf             `json:"swf,omitempty"`
	Provider                  Provider        `json:"provider,omitempty"`
	VpnDetected               bool            `json:"vpnDetected,omitempty"`
	ServerList                []ServerList    `json:"serverList,omitempty"`
	Server                    Server          `json:"server,omitempty"`
	LatencyProtocol           string          `json:"latencyProtocol,omitempty"`
	DownloadProtocol          string          `json:"downloadProtocol,omitempty"`
	UploadProtocol            string          `json:"uploadProtocol,omitempty"`
	Host                      string          `json:"host,omitempty"`
	Port                      int             `json:"port,omitempty"`
	ServerVersion             string          `json:"serverVersion,omitempty"`
	ServerBuild               string          `json:"serverBuild,omitempty"`
}

type Location struct {
	Latitude  float64 `json:"latitude,omitempty"`
	Longitude float64 `json:"longitude,omitempty"`
}

type Local struct {
	Combined   int     `json:"combined,omitempty"`
	Average    float64 `json:"average,omitempty"`
	Mst6620    float64 `json:"mst_66_20,omitempty"`
	Mst6630    float64 `json:"mst_66_30,omitempty"`
	Mst7530    float64 `json:"mst_75_30,omitempty"`
	Superspeed float64 `json:"superspeed,omitempty"`
}

type Remote struct {
	Combined   int     `json:"combined,omitempty"`
	Average    float64 `json:"average,omitempty"`
	Mst6620    float64 `json:"mst_66_20,omitempty"`
	Mst6630    float64 `json:"mst_66_30,omitempty"`
	Mst7530    float64 `json:"mst_75_30,omitempty"`
	Superspeed float64 `json:"superspeed,omitempty"`
}

type UploadSpeeds struct {
	Local  Local  `json:"local,omitempty"`
	Remote Remote `json:"remote,omitempty"`
}

type DownloadSpeeds struct {
	Local Local `json:"local,omitempty"`
}

type Rtt struct {
	Iqm    float64 `json:"iqm,omitempty"`
	Mean   float64 `json:"mean,omitempty"`
	Median float64 `json:"median,omitempty"`
	Min    float64 `json:"min,omitempty"`
	Max    float64 `json:"max,omitempty"`
}

type Tcp struct {
	Jitter    float64 `json:"jitter,omitempty"`
	Rtt       Rtt     `json:"rtt,omitempty"`
	Count     int     `json:"count,omitempty"`
	Elapsed   float64 `json:"elapsed,omitempty"`
	Timestamp float64 `json:"timestamp,omitempty"`
}

type DownloadLatency struct {
	Tcp Tcp `json:"tcp,omitempty"`
}

type UploadLatency struct {
	Tcp Tcp `json:"tcp,omitempty"`
}

type Download struct {
	Id            int    `json:"id,omitempty"`
	Hostname      string `json:"hostname,omitempty"`
	Port          int    `json:"port,omitempty"`
	ServerVersion string `json:"serverVersion,omitempty"`
	ServerBuild   string `json:"serverBuild,omitempty"`
	Bytes         int    `json:"bytes,omitempty"`
	Sponsor       string `json:"sponsor,omitempty"`
	Name          string `json:"name,omitempty"`
	Latitude      string `json:"latitude,omitempty"`
	Longitude     string `json:"longitude,omitempty"`
}

type Upload struct {
	Id            int    `json:"id,omitempty"`
	Hostname      string `json:"hostname,omitempty"`
	Port          int    `json:"port,omitempty"`
	ServerVersion string `json:"serverVersion,omitempty"`
	ServerBuild   string `json:"serverBuild,omitempty"`
	Bytes         int64  `json:"bytes,omitempty"`
	Sponsor       string `json:"sponsor,omitempty"`
	Name          string `json:"name,omitempty"`
	Latitude      string `json:"latitude,omitempty"`
	Longitude     string `json:"longitude,omitempty"`
}

type Servers struct {
	Download []Download `json:"download,omitempty"`
	Upload   []Upload   `json:"upload,omitempty"`
}

type ClosestPingDetails struct {
	ExternalIp string    `json:"externalIp,omitempty"`
	Server     int       `json:"server,omitempty"`
	Jitter     float64   `json:"jitter,omitempty"`
	Latency    float64   `json:"latency,omitempty"`
	Success    bool      `json:"success,omitempty"`
	Pings      []float64 `json:"pings,omitempty"`
	Version    Version   `json:"version,omitempty"`
}

type ServerSelection struct {
	ClosestPingDetails []ClosestPingDetails `json:"closestPingDetails,omitempty"`
}
