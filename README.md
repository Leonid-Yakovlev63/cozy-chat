# Cozy Chat

```bash
cp config.example.yaml config.yaml
```

```bash
go run ./cmd/app -config config.yaml`
```

## DevOps

### MongoDB

```bash
cp .env.example .env
```

```bash
docker compose up -d --wait mongodb
```

### Minikube

```bash
minikube -p minikube image load cozy-chat:3
```

```bash
helm install cozy-chat ./chart/cozy-chat
```

```bash
kubectl -n cozy-chat-ns create secret generic cozy-chat-config --from-file=config.yaml
```
