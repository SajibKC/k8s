## Kubernetes Pod Manager CLI

A simple Cobra-based CLI written in Go to create, list, update, and delete Kubernetes pods using the official client-go
 library.

This tool wraps common pod operations into easy-to-use commands.

## Project Structure
mycli/
 ├── main.go                # Entry point (runs Cobra root command)
 ├── cmd/
 │    ├── root.go           # Root Cobra command
 │    ├── create.go         # Create pod command
 │    ├── list.go           # List pods command
 │    ├── update.go         # Update pod command
 │    ├── delete.go         # Delete pod command
 └── k8s/
      └── client.go         # Shared Kubernetes client helper

## Features

Create a Pod (nginx-based demo pod).

List Pods in the default namespace.

Update Pod labels (version=v2).

Delete Pod (demo-pod).

Shared Kubernetes client logic for reuse across commands.

⚡ Prerequisites

Go 1.22+

kubectl
 (configured)

Access to a running Kubernetes cluster (via ~/.kube/config).

## Installation

Clone this repository:

git clone https://github.com/SajibKC/k8s.git


Build the CLI binary:

go build -o mycli

## Usage

Run the CLI with:

./mycli <command>

# Available Commands
1. Create a Pod
./mycli create


Creates a pod named demo-pod running nginx:latest in the default namespace.

2. List Pods
./mycli list


Lists all pods in the default namespace with their status.

3. Update a Pod
./mycli update


Updates demo-pod by adding a label version=v2.

4. Delete a Pod
./mycli delete


Deletes demo-pod from the default namespace.

## Development Notes

All commands share a common Kubernetes client (k8s/client.go).

You can extend this CLI with more Kubernetes resource operations (services, deployments, etc).

The project uses spf13/cobra
 for CLI scaffolding.

## Example Workflow
./mycli create     # Create demo-pod
./mycli list       # See demo-pod running
./mycli update     # Add label version=v2
./mycli delete     # Remove demo-pod