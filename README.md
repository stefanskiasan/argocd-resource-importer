# 🎯 ArgoCD Resource Importer

ArgoCD Config Management Plugin that discovers unmanaged Kubernetes resources and automatically imports them as Helm charts with ArgoCD Applications.

## ✨ Features

- 🔍 **Auto-Discovery**: Scans Kubernetes cluster for resources not managed by ArgoCD
- 📦 **Helm Chart Generation**: Uses [Helmify](https://github.com/arttor/helmify) to convert K8s manifests to charts
- 🎨 **ArgoCD Application Creation**: Generates ready-to-use ArgoCD Application manifests
- 🌐 **Web UI**: User-friendly web interface for easy operation
- 🚀 **CLI Support**: Command-line interface for automation and CI/CD

## 🏗️ Architecture

```
┌─────────────────┐
│  Web UI / CLI   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│   Discovery     │  Scans cluster for unmanaged resources
│     Engine      │  (no argocd.argoproj.io annotations)
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│    Helmify      │  Converts K8s YAML → Helm Chart
│   Integration   │
└────────┬────────┘
         │
         ▼
┌─────────────────┐
│  ArgoCD App     │  Generates Application manifests
│   Generator     │
└─────────────────┘
```

## 🚀 Quick Start

### Prerequisites

- Kubernetes cluster access
- ArgoCD installed
- Helmify binary (automatically included in Docker image)

### Installation

#### Option 1: Docker (Recommended)

```bash
docker run -p 8080:8080 \
  -v ~/.kube/config:/home/argocd/.kube/config \
  ghcr.io/stefanskiasan/argocd-resource-importer:latest server
```

Then open http://localhost:8080 in your browser.

#### Option 2: Build from Source

```bash
# Clone repository
git clone https://github.com/stefanskiasan/argocd-resource-importer.git
cd argocd-resource-importer

# Build binary
go build -o resource-importer ./cmd/main.go

# Install Helmify
curl -L https://github.com/arttor/helmify/releases/download/v0.4.14/helmify_Linux_x86_64.tar.gz | tar -xz -C /usr/local/bin

# Run Web UI
./resource-importer server
```

#### Option 3: ArgoCD Plugin

Add to your ArgoCD ConfigMap:

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: argocd-cm
  namespace: argocd
data:
  configManagementPlugins: |
    - name: resource-importer
      generate:
        command: ["/usr/local/bin/resource-importer", "discover"]
```

## 📖 Usage

### Web UI

1. Start the server:
   ```bash
   resource-importer server --port 8080
   ```

2. Open http://localhost:8080

3. Configure discovery settings:
   - **Namespace**: Leave empty for all namespaces or specify one
   - **Output Directory**: Where to save generated charts

4. Click "Discover Resources"

### CLI

#### Discover all unmanaged resources:
```bash
resource-importer discover
```

#### Discover in specific namespace:
```bash
resource-importer discover --namespace production
```

#### Custom output directory:
```bash
resource-importer discover --output-dir ./charts
```

## 📁 Output Structure

```
output/
├── production-my-app/
│   ├── Chart.yaml
│   ├── values.yaml
│   ├── templates/
│   │   ├── deployment.yaml
│   │   └── service.yaml
│   └── argocd-application.yaml
└── staging-another-app/
    ├── Chart.yaml
    └── ...
```

## 🔧 Configuration

### Environment Variables

- `KUBECONFIG`: Path to kubeconfig file (default: `~/.kube/config`)
- `PORT`: Web UI port (default: `8080`)
- `OUTPUT_DIR`: Default output directory (default: `./output`)

### ArgoCD Plugin Configuration

Create `argocd-resource-importer.yaml` in your repository to enable auto-discovery:

```yaml
apiVersion: v1
kind: Config
discovery:
  enabled: true
  namespaces:
    - production
    - staging
  excludeKinds:
    - Pod
    - ReplicaSet
```

## 🎨 Web UI Screenshots

### Discovery Dashboard
![Discovery Dashboard](docs/screenshots/dashboard.png)

### Success View
![Success View](docs/screenshots/success.png)

## 🔍 How It Works

1. **Discovery Phase**
   - Connects to Kubernetes cluster
   - Lists Deployments, StatefulSets, Services, etc.
   - Filters resources without ArgoCD annotations:
     - `argocd.argoproj.io/tracking-id`
     - `argocd.argoproj.io/instance`

2. **Chart Generation Phase**
   - Exports resource YAML manifests
   - Pipes to Helmify for chart conversion
   - Organizes templates and values

3. **ArgoCD Integration Phase**
   - Generates Application manifests
   - Configures sync policies
   - Sets up automated deployment

## 🛠️ Development

### Project Structure

```
.
├── cmd/
│   └── main.go              # CLI entry point
├── pkg/
│   ├── discovery/           # Resource discovery logic
│   │   └── discovery.go
│   └── server/              # Web server
│       └── server.go
├── web/                     # React Web UI
│   ├── src/
│   │   ├── App.jsx
│   │   └── main.jsx
│   └── package.json
├── plugin.yaml              # ArgoCD plugin config
└── Dockerfile
```

### Build and Test

```bash
# Run tests
go test ./...

# Build binary
go build -o resource-importer ./cmd/main.go

# Run locally
./resource-importer server

# Build Docker image
docker build -t argocd-resource-importer .
```

## 🔐 Security Considerations

- Uses read-only Kubernetes permissions for discovery
- No automatic Git commits (manual review required)
- Respects namespace RBAC policies
- All generated charts should be reviewed before deployment

## 🤝 Contributing

Contributions welcome! Please:

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## 📝 License

MIT License - see [LICENSE](LICENSE) file

## 🙏 Credits

- [Helmify](https://github.com/arttor/helmify) - Kubernetes YAML to Helm chart converter
- [ArgoCD](https://argo-cd.readthedocs.io/) - Declarative GitOps CD for Kubernetes

## 📞 Support

- 🐛 [Report Issues](https://github.com/stefanskiasan/argocd-resource-importer/issues)
- 💬 [Discussions](https://github.com/stefanskiasan/argocd-resource-importer/discussions)
- 📖 [Documentation](https://github.com/stefanskiasan/argocd-resource-importer/wiki)

## 🗺️ Roadmap

- [ ] Support for more resource types (ConfigMaps, Secrets, etc.)
- [ ] Git repository integration for auto-commit
- [ ] Scheduled discovery (CronJob mode)
- [ ] Slack/Teams notifications
- [ ] Multi-cluster support
- [ ] Custom resource templates
- [ ] Dry-run mode with preview
- [ ] Resource dependency detection
