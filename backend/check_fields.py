import json, urllib.request

S3_URL = "https://phantombuster.s3.amazonaws.com/Cs4nkYT0uvU/E65nX3Qg0nc9vbesze8j6g/result.json"

with urllib.request.urlopen(S3_URL) as r:
    data = json.loads(r.read())

p = data[0]
print("All keys:", list(p.keys()))
print("\nURL-related fields:")
for k, v in p.items():
    if any(x in k.lower() for x in ['linkedin', 'url', 'profile', 'vmid', 'member', 'id']):
        print(f"  {k}: {v}")
