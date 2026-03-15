# kubectl-replace

kubectl-replace is a kubectl plugin designed to simplify the deployment of Kubernetes manifests using templates. This tool allows developers and Kubernetes operators to template their YAML or JSON manifests using variables defined in external files, facilitating the management of dynamic and reusable configurations in development, staging, and production environments.

## Features

- **Manifest Templating**: Replace placeholders in Kubernetes manifests with variables from external files.
- **kubectl Integration**: Seamlessly integrates as a kubectl plugin for direct command-line usage.
- **Multi-Platform Support**: Built for Linux, macOS, and Windows on amd64 and arm64 architectures.
- **Flexible Configuration**: Supports custom kubeconfig paths, namespaces, and verbose logging.
- **Extensible CLI**: Built with Cobra framework, allowing for future subcommands and extensions.

## Installation

1. Download the appropriate binary for your platform from the [releases page](https://github.com/jose78/kubectl-replace/releases).
2. Rename the binary to `kubectl-replace` and place it in a directory in your PATH (e.g., `/usr/local/bin`).
3. Verify installation: `kubectl replace --help`.

## Usage

The plugin is invoked via kubectl:

```
kubectl replace [flags] file_template file_vars
```

- `file_template`: Path to the Kubernetes manifest template file (YAML or JSON).
- `file_vars`: Path to the variables file (YAML or JSON) containing the values to substitute.

### Flags

- `--kubeconfig, -k`: Path to the Kubernetes config file (default: `$HOME/.kube/config`).
- `--namespace, -n`: Default Kubernetes namespace.
- `--verbose, -v`: Enable verbose output.

## Example

Given a template file `deployment.yaml`:

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{.appName}}
spec:
  replicas: {{.replicas}}
  template:
    spec:
      containers:
      - name: {{.appName}}
        image: {{.image}}
```

And a variables file `vars.yaml`:

```yaml
appName: my-app
replicas: 3
image: nginx:latest
```

Run:

```
kubectl replace deployment.yaml vars.yaml
```

This will template the manifest and apply it to your Kubernetes cluster.


## Contributing

Contributions are welcome! Please open issues or submit pull requests on GitHub.

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
