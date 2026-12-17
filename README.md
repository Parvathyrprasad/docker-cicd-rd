# Docker and CI/CD – R&D Project

## Project Overview

This project demonstrates the fundamentals of Docker containerization and Continuous Integration (CI) using GitHub Actions.

A small REST application was developed using Go. It provides two endpoints, includes automated tests, runs inside a Docker container, and uses a GitHub Actions pipeline to automatically execute tests and build a Docker image whenever code is pushed.

## Technologies Used

- Go
- Docker
- Dockerfile
- Git and GitHub
- GitHub Actions
- Automated Testing

## Application Features

The application provides the following endpoints:

| Method | Endpoint | Description | Expected Status |
|---|---|---|---|
| GET | `/health` | Checks application health | 200 OK |
| GET | `/hello` | Returns a hello message | 200 OK |
| GET | `/invalid` | Tests an unsupported route | 404 Not Found |

## Automated Testing

Three automated tests were implemented using Go's testing package.

1. **TestHealthEndpoint:** Verifies that the health endpoint returns the expected response.
2. **TestHelloEndpoint:** Verifies that the hello endpoint returns the expected message.
3. **TestInvalidEndpoint:** Verifies that an unsupported endpoint returns HTTP 404.

Run the tests locally:

```bash
go test -count=1 -v ./...
```

## Docker Implementation

A multi-stage Dockerfile was created to compile the Go application and package the executable into a minimal runtime image.

### Build the Docker image

```bash
docker build -t docker-cicd-rd:local .
```

### Run the container

```bash
docker run -d --name docker-cicd-rd-container -p 8081:8080 docker-cicd-rd:local
```

### Verify the container

```bash
docker ps
```

### Test the endpoints

```bash
curl -i http://localhost:8081/health
curl -i http://localhost:8081/hello
curl -i http://localhost:8081/invalid
```

### Stop and remove the container

```bash
docker stop docker-cicd-rd-container
docker rm docker-cicd-rd-container
```

## GitHub Actions CI/CD Pipeline

A GitHub Actions workflow was configured at:

`.github/workflows/ci.yml`

The pipeline is triggered automatically on every push to the repository.

### Pipeline workflow

**Job 1 – Run Go Tests**

- Checks out the repository.
- Sets up the Go version specified in `go.mod`.
- Executes all automated tests.

**Job 2 – Build Docker Image**

- Checks out the repository.
- Builds the Docker image.

The Docker build job depends on the test job using:

```yaml
needs: test
```

Therefore, the Docker image build runs only when all automated tests pass.

## Pipeline Failure and Recovery Experiment

To verify the pipeline's behaviour, the health endpoint test assertion was intentionally modified to expect an incorrect response.

### Failure scenario

- The health endpoint test failed.
- The test job reported failure.
- The Docker image build job was skipped.

### Recovery scenario

- The original test assertion was restored.
- All three automated tests passed.
- The Docker image was built successfully.

This experiment verified that the pipeline prevents the Docker image build from proceeding when automated tests fail.

## Repository Structure

```text
docker-cicd-rd/
│
├── .github/
│   └── workflows/
│       └── ci.yml
│
├── .dockerignore
├── Dockerfile
├── go.mod
├── main.go
├── main_test.go
└── README.md
```

## Key Learnings

- Understanding Docker images and containers.
- Creating Dockerfiles and building images.
- Running and testing containerized applications.
- Understanding port mapping and container execution.
- Writing automated tests in Go.
- Configuring GitHub Actions workflows.
- Understanding CI/CD pipeline jobs and dependencies.
- Verifying pipeline failure handling and successful recovery.
- Managing source code using Git and GitHub.

## GitHub Repository

[Docker and CI/CD R&D Project](https://github.com/Parvathyrprasad/docker-cicd-rd)

---

**Project Status:** Completed