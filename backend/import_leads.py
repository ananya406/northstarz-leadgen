import json, urllib.request

S3_URL = "https://phantombuster.s3.amazonaws.com/Cs4nkYT0uvU/E65nX3Qg0nc9vbesze8j6g/result.json"
BACKEND_URL = "http://localhost:8080/webhooks/phantombuster-direct"

print("Fetching leads from S3...")
with urllib.request.urlopen(S3_URL) as r:
    profiles = json.loads(r.read())

print(f"Got {len(profiles)} profiles. Sending to backend...")

payload = json.dumps({
    "status": "finished",
    "agentId": "7369249021927315",
    "containerId": "manual-import",
    "resultObject": json.dumps(profiles)
}).encode()

req = urllib.request.Request(BACKEND_URL, data=payload, headers={"Content-Type": "application/json"}, method="POST")
with urllib.request.urlopen(req) as r:
    result = json.loads(r.read())

print("Backend response:", json.dumps(result, indent=2))
