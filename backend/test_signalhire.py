import json, urllib.request

API_KEY = "202.QStk93SRU7ojjPuKxdPzuwUZKN6o"
URL = "https://api.signalhire.com/v1/candidate/search"

payload = json.dumps({"items": [{"linkedin": "https://linkedin.com/in/passionhr"}]}).encode()
req = urllib.request.Request(URL, data=payload, headers={
    "x-api-key": API_KEY,
    "Content-Type": "application/json"
}, method="POST")

try:
    with urllib.request.urlopen(req) as r:
        result = json.loads(r.read())
        print("Status:", r.status)
        print(json.dumps(result, indent=2))
except urllib.error.HTTPError as e:
    print("HTTP Error:", e.code, e.reason)
    print(e.read().decode())
