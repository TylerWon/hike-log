# deploy

## Architecture

### Application

The backend and frontend of the application run in a Kubernetes cluster on a Hetzner VPS. Access the Hetzner console to manage the VPS configuration. To connect to the VPS or Kubernetes cluster directly, see below.

K3s was used to bootstrap the Kubernetes cluster on the VPS. It comes with some add-ons installed (ex. containerd/cri-dockerd container runtime, Flannel Container Network Interface, etc.). Additional add-ons were installed manually:

- `cert-manager` for generating TLS certificates to secure the Ingress
- `sealed-secrets` for creating encrypted Secret manifests which can be added to version control
- `kube-prometheus-stack` for Prometheus monitoring, AlertManager alerts, and Grafana visualizations
- `loki` for log storage
- `grafana-alloy` for log collection

All Kubernetes manifests for the application are located in [deploy/](.).

### Container image registry

Container images for the backend and frontend apps are stored in the GitHub Container Registry (GHCR). They are available in the [hike-log-frontend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-frontend) and [hike-log-backend](https://github.com/TylerWon/hike-log/pkgs/container/hike-log-backend) GitHub packages.

### Database

NeonDB is used for the database. Access the Neon console to manage the database configuration.

### Object storage

Cloudflare R2 is used for object storage. The bucket is publicly accessible at [r2.hikelog.tylerwon.com](https://r2.hikelog.tylerwon.com). Access the Cloudflare console to manage the R2 bucket configuration.

### DNS

The frontend is available at [hikelog.tylerwon.com](https://hikelog.tylerwon.com) while the backend runs at [api.hikelog.tylerwon.com](https://api.hikelog.tylerwon.com]). Both these domains point to the VPS running the application Kubernetes cluster. The DNS provider for tylerwon.com is Cloudflare. Access the Cloudflare console to manage the DNS configuration.

## Kubernetes cluster set-up

Prerequisites:

- `kubectl`, `helm`, `kubeseal` installed

1. Connect to the VPS. See the "Connecting to the VPS from your machine" instructions below.
2. Install k3s: `curl -sfL https://get.k3s.io | sh -s - server --secrets-encryption`
3. Connect to the Kubernetes cluster from your machine. See the "Connecting to the Kubernetes cluster from your machine" instructions below.
4. Install `cert-manager`: `kubectl apply -f https://github.com/cert-manager/cert-manager/releases/download/v1.21.3/cert-manager.yaml`
5. Install `sealed-secrets`: `kubectl apply -f https://github.com/bitnami/sealed-secrets/releases/download/v0.41.2/controller.yaml`
6. Install `kube-prometheus-stack`: `helm install kube-prometheus-stack oci://ghcr.io/prometheus-community/charts/kube-prometheus-stack --version 96.5.0 -f deploy/monitoring/kube-prometheus-stack-values.yaml -n monitoring --create-namespace`
7. Install `loki`: `helm install loki oci://ghcr.io/grafana-community/helm-charts/loki --version 22.6.0 -f deploy/logging/loki-values.yaml -n logging --create-namespace`
8. Install `grafana-alloy`: `helm install alloy oci://ghcr.io/grafana/helm-charts/alloy --version 1.17.0 -f deploy/logging/alloy-values.yaml -n logging --create-namespace`
9. Recreate the `SealedSecret` manifests as the existing manifests are encrypted using the public key from a different cluster's sealed-secrets controller. See the "Creating a SealedSecret manifest" instructions below.
10. Create the `ci-cd` and `app` namespaces: `kubectl create namespace ci-cd` and `kubectl create namespace app`
11. Apply the manifests: `kubectl apply -k deploy`
12. Obtain the certificate authority data and token from the "ci-cd-service-account-credentials-secret" `Secret`:

```shell
kubectl get secret ci-cd-service-account-credentials-secret -n ci-cd -o jsonpath='{.data.ca\.crt}'
kubectl get secret ci-cd-service-account-credentials-secret -n ci-cd -o jsonpath='{.data.token}' | base64 --decode
```

13. Edit the `KUBECONFIG` GitHub secret to use the credentials for the new CI/CD `ServiceAccount`:

```yaml
apiVersion: v1
kind: Config
clusters:
  - name: hike-log-cluster
    cluster:
      server: https://<VPS_IP_ADDRESS>:6443
      certificate-authority-data: <BASE64_CA_CRT>
users:
  - name: hike-log-ci-cd-user
    user:
      token: <TOKEN>
contexts:
  - name: hike-log
    context:
      cluster: hike-log-cluster
      user: hike-log-ci-cd-user
current-context: hike-log
```

13. Edit the DNS records in Cloudflare for [api.hikelog.tylerwon.com](https://api.hikelog.tylerwon.com) and [hikelog.tylerwon.com](https://hikelog.tylerwon.com) to point to the VPS
14. Visit [hikelog.tylerwon.com](https://hikelog.tylerwon.com) and check application works

## Deployment process

### The `deploy` workflow

Deployments are automated with the [deploy](../.github/workflows/deploy.yaml) GitHub workflow. Simply push a change to the `production` branch to run the workflow. Changes to the branch require a PR.

The workflow authenticates with the cluster using the ServiceAccount defined in [ci-cd/](./ci-cd). If you are using the workflow to deploy to a cluster for the first time, these manifests should be applied manually first so the credentials can be added to a GitHub secret for the workflow. This is covered in the "Kubernetes cluster set-up" instructions.

### Rolling back

If a deploy went bad, revert the last PR on the `production` branch.

## Secrets management

Secrets are published to the repository as `SealedSecret`s which are encrypted secret manifests. A controller is configured in the cluster to unencrypt `SealedSecret`s into normal `Secret`s when they applied. This simplifies the deploy workflow as secrets do not need to be obtained from outside the repository (ex. from GitHub secrets) at runtime.

### Creating a SealedSecret manifest

Prerequisites:

- `kubeseal` installed
- Connected to the Kubernetes cluster

1. Create a normal `Secret` manifest
2. Use `kubeseal` to create a `SealedSecret` from the `Secret`: `kubeseal -f my-secret.yaml -w my-sealed-secret.yaml`

## Monitoring

Prometheus is used for monitoring the application and its infrastructure. It was installed in the Kubernetes cluster with the `kube-prometheus-stack` Helm chart. The backend is instrumented with Prometheus to collect some custom metrics, while Prometheus components (ex. node-exporter) are used to obtain other metrics. Alerts have been configured on these metrics and a message is sent to a Discord channel when an alert is triggered.

The Prometheus dashboard can be accessed through port-forwarding: `kubectl -n monitoring port-forward svc/kube-prometheus-stack-prometheus 8080:9090` then go to [http://localhost:8080](http://localhost:8080)

The Grafana dashboard can be accessed in a similar fashion and provides a more useful interface: `kubectl -n monitoring port-forward svc/kube-prometheus-stack-grafana 8081:80` then go to [http://localhost:8081](http://localhost:8081)

## Logging

Logs are collected from the backend, frontend, and ingress pods with Grafana Alloy and shipped to Loki for storage.
Loki has been configured as a data source for Grafana so logs can be queried through the Grafana dashboard: Go to  
"Explore" and pick Loki as the data source. Filter on labels such as namespace, pod, and container to narrow down the
logs to the ones you want.

## Connecting to the VPS from your machine

1. Open a terminal
2. Connect via SSH by running `ssh root@<VPS_IP_ADDRESS>`
   - Note: The server was configured with an SSH key when it was provisioned. You must have this SSH key on your machine in order to connect.
3. Verify the terminal prints `Welcome to Ubuntu 26.04.1 LTS (GNU/Linux 7.0.0-44-generic x86_64)`

## Connecting to the Kubernetes cluster from your machine

1. Connect to the VPS
2. Copy the kubeconfig from `/etc/rancher/k3s/k3s.yaml` to your machine. For example: `scp root@<VPS_IP_ADDRESS>:/etc/rancher/k3s/k3s.yaml ~/Downloads`.
   - Note: The kubeconfig resets on cluster restart
3. Replace the IP in the `server` field with the IP of the VPS
4. If you already have a kubeconfig on your machine, either merge the new config into it or keep them separate. Otherwise, simply move the new config to `~/.kube/config`.
5. Try a kubectl command to test the connection: `kubectl get namespace`
