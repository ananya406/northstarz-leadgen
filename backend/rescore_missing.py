"""Re-import only leads that have score=0 to trigger AI scoring for them."""
import json, urllib.request

S3_URL = "https://phantombuster.s3.amazonaws.com/Cs4nkYT0uvU/E65nX3Qg0nc9vbesze8j6g/result.json"
BACKEND_URL = "http://localhost:8080/webhooks/phantombuster-direct"

# Get current unscored leads from DB via API
import urllib.request, json

# Fetch all profiles from S3
with urllib.request.urlopen(S3_URL) as r:
    profiles = json.loads(r.read())

print(f"Sending {len(profiles)} profiles — backend will dedup already-saved ones and score any missing...")

payload = json.dumps({
    "status": "finished",
    "agentId": "7369249021927315",
    "containerId": "rescore-run",
    "resultObject": json.dumps(profiles)
}).encode()

req = urllib.request.Request(BACKEND_URL, data=payload,
    headers={"Content-Type": "application/json"}, method="POST")
with urllib.request.urlopen(req) as r:
    result = json.loads(r.read())

print("Response:", json.dumps(result, indent=2))
print("New leads will be scored. Existing scored leads are deduped and skipped.")
