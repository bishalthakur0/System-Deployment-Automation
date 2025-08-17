# System Deployment Automation with Ansible & Go

## Project Overview
This project provides an automated way to provision Linux servers, configure services, and monitor system resources. It combines Ansible’s infrastructure automation capabilities with a lightweight Go utility that collects CPU and memory usage metrics. The integration enables a fully automated DevOps workflow with real-time visibility into system health.

## Goals & Objectives
- Automate server provisioning using Ansible to reduce manual setup effort.
- Monitor resource utilization (CPU & memory) on Linux servers using a lightweight Go program.
- Integrate monitoring into automation workflows by triggering Ansible tasks based on resource thresholds.
- Ensure scalability and repeatability in deploying and managing servers.

## Key Features

### 3.1 Infrastructure Automation (Ansible)
- Provision Linux servers with predefined roles.
- Install & configure required packages (e.g., Docker, Nginx, databases).
- Manage users, permissions, and security hardening.
- Automated service restarts on configuration changes.

### 3.2 Monitoring Utility (GoLang)
- Collect CPU usage (%) and memory utilization (MB & %).
- Lightweight daemon/service that runs in the background.
- Expose metrics via a simple CLI or HTTP endpoint.
- Low overhead to avoid resource bottlenecks.

### 3.3 Ansible–Go Integration
- Fetch metrics from the Go monitoring tool.
- Define playbook conditions (e.g., if CPU > 85%, scale up services).
- Automate scaling or alerting tasks.

## Functional Requirements

### 4.1 Deployment
- FR1: Playbooks must provision a fresh Linux server within <5 minutes.
- FR2: Roles for web server, database, and application server setup.
- FR3: Go monitoring tool must deploy automatically as part of Ansible playbook.

### 4.2 Monitoring
- FR4: Go tool must report CPU & memory usage every 5 seconds.
- FR5: Metrics must be queryable by Ansible tasks.
- FR6: Thresholds must be configurable (e.g., CPU > 85%, Memory > 80%).

### 4.3 Automation Actions
- FR7: If CPU > threshold, Ansible should trigger scaling or service restart.
- FR8: If memory usage exceeds threshold, Ansible should clear cache or restart service.
- FR9: Logs should be stored for audit purposes.

## Non-Functional Requirements (NFRs)
- **Performance**: Monitoring tool must use <2% CPU and <50MB RAM.
- **Scalability**: System should handle 100+ servers in parallel.
- **Security**: All communications between Go tool and Ansible must be secure (SSH, TLS optional).
- **Portability**: Must support major Linux distros (Ubuntu, CentOS, Debian).
- **Reliability**: Should recover gracefully if playbooks or monitoring fail.

## Success Metrics
- 90% reduction in manual provisioning time.
- Automated provisioning accuracy > 95%.
- Monitoring tool response time < 1 second.
- 99% uptime of deployed services after automation.

## Deliverables
- Ansible playbooks & roles for Linux provisioning.
- GoLang system monitoring utility (binary + source code).
- Integration scripts/playbooks linking Go monitoring with Ansible.
- Documentation (README, setup guide).
- Demo showcasing provisioning + monitoring integration.