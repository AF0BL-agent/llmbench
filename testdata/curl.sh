curl -s http://127.0.0.1:11434/api/generate -d '{"model":"glm-5.3-flash:cloud","prompt":"1+1","stream":true}' > actual-glm53cloud.jsonl
curl -s http://127.0.0.1:11434/api/generate -d '{"model":"ornith1.5-9B-Q4KM:latest","prompt":"1+1","stream":true}' > actual-ornith.jsonl
