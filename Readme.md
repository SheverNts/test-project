# DevOps CI/CD Pipeline

CI/CD pipeline implementation for modern application deployment.

![CI/CD Pipeline Diagram](misc/image.png)

## Pipeline Overview

The CI/CD pipeline illustrated above shows the complete flow from source code to production deployment, incorporating best practices for continuous integration and continuous deployment.

## Pipeline Stages

### 1. Source Control
- **Git Repository**: Central source of truth for all code changes
- **Branching Strategy**: Feature branches merged into main/master
- **Pull Requests**: Code review and quality gates before merging

### 2. Continuous Integration (CI)
Triggered on code commits and pull requests
**Stages:**
- **Code Quality Checks**:
  - Linting and formatting validation
  - Static code analysis
  - Security vulnerability scanning
- **Unit tests**:
  - Unit tests execution for the application 
  - If unit test case fails, Fail the CI 
- **Build**
  -  Build the artifact and push it to registry
- **Security Scan**
  -  Scan the aftifact for security vulnerability
  -  If it fails block the release

- **Integration Test**
  - Deploy the newly build artifact and deploy it in test environment and run the integration test
  - If integration test fails, Block the CI release
  
### 3. Continuous Deployment (CD)
- **Environment Promotion**:
  - Development → Staging → Production
  - Automated deployment with approval gates

**Stages:**

- **Pre SanityTest:**
  - Check the environment is healthy by running the sanity test, It it pass move to next stage or fail the deployment

- **Deployment**
  - Deploy the service to the environment it is basically rolling update.

- **Post SanityTest:**
  - Check the environment is healthy after the deployment by running the sanity test, It it pass move to next stage or Rollback to Previous version

- **Rollback:**
  - Rollback to previpus version in-case of failure 




### 3. Secret Management:
**First Approach (More Secure):**

 Store the secret in the AWS secret Manager and fetch the secrets during the container startup and store in the memory, Use it when ever it is needed.

**Second Approach:**

Use External secret manager to fetch secret and create K8 secret, K8 secret will consumed by Application.



### To Run the Healthcheck script:

```bash 
git clone git@github.com:SheverNts/test-project.git && test-project
go run main.go 
```
