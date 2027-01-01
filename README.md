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
minikube start --cni=calico --memory=8192 --cpus=4
```

```bash
minikube addons enable dashboard
```

#### Установка GatewayAPI

##### Версии

```bash
export GATEWAY_API_VERSION="v1.7.1"
export KGATEWAY_VERSION="2.5.3"
```

##### GatewayAPI

```bash
kubectl apply -f https://github.com/kubernetes-sigs/gateway-api/releases/download/${GATEWAY_API_VERSION}/standard-install.yaml
```

Проверка установки

```bash
kubectl get crd | grep gateway.networking.k8s.io
```

##### Kgateway

Установка CRD Kgateway

```bash
helm upgrade -i kgateway-crds oci://cr.kgateway.dev/kgateway-dev/charts/kgateway-crds \
  --create-namespace \
  --namespace kgateway-system \
  --version "${KGATEWAY_VERSION}"
```

Установка Kgateway Control Plane

```bash
helm upgrade -i kgateway oci://cr.kgateway.dev/kgateway-dev/charts/kgateway \
  --namespace kgateway-system \
  --version "${KGATEWAY_VERSION}" \
  --set controller.image.pullPolicy=Always
```

Проверка установки

```bash
kubectl get pods -n kgateway-system
kubectl get deploy -n kgateway-system
kubectl get gatewayclass
```

Если GatewayClass kgateway не появился

```bash
kubectl get gatewayclass -A
kubectl get events -n kgateway-system --sort-by=.lastTimestamp | tail -30
```

##### Поднять общий Gateway

```bash
kubectl apply -f gateway.yaml
```

## Установка чарта

```bash
docker compose -f docker-compose.yml -f docker-compose.minikube.yml up -d --wait mongodb
```

```bash
minikube -p minikube image load cozy-chat:4
```

```bash
docker build -t cozy-chat-frontend:1 frontend
```

```bash
minikube -p minikube image load cozy-chat-frontend:1
```

```bash
helm install cozy-chat ./chart/cozy-chat --values ./chart/cozy-chat/values.yaml
```

```bash
kubectl -n cozy-chat-ns create secret generic cozy-chat-config --from-file=config.yaml 
```

Удалить секрет

```bash
kubectl -n cozy-chat-ns delete secret cozy-chat-config
```
