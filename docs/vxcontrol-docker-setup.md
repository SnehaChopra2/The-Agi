# VXControl Docker Image Setup Guide

## Problem Summary

You've been experiencing issues with ZAP CLI and other security tools. The solution is to configure PentAGI to use the `vxcontrol/kali-linux` Docker image by default, which comes pre-installed with all the necessary penetration testing tools, including ZAP CLI.

## What is vxcontrol/kali-linux?

The `vxcontrol/kali-linux` image is a specialized Docker container that includes:

### 🛠️ Pre-installed Security Tools
- **ZAP (OWASP Zed Attack Proxy)** - For web application security testing
- **Nmap** - Network discovery and security auditing
- **SQLmap** - Automatic SQL injection detection and exploitation
- **Nikto** - Web server scanner
- **Gobuster** - Directory/file & DNS busting tool
- **Subfinder** - Subdomain discovery tool
- **Amass** - Network mapping and asset discovery
- **Nuclei** - Vulnerability scanner
- **And many more penetration testing tools**

### 🔧 Benefits of Using Default Image
1. **No Tool Installation Issues** - All tools are pre-installed and properly configured
2. **Consistent Environment** - Same tools and versions across all assessments
3. **Faster Execution** - No need to install tools during testing
4. **Reliable Dependencies** - All tool dependencies are resolved
5. **Optimized Performance** - Image is optimized for security testing workflows

## Configuration Changes Made

### Updated .env File
```bash
# Before (causing ZAP CLI issues)
DOCKER_DEFAULT_IMAGE=
DOCKER_DEFAULT_IMAGE_FOR_PENTEST=

# After (solves ZAP CLI issues)
DOCKER_DEFAULT_IMAGE=vxcontrol/kali-linux:latest
DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol/kali-linux:latest
```

## How This Fixes ZAP CLI Issues

### Previous Problems
1. **Missing ZAP Installation** - Default images might not have ZAP CLI installed
2. **Broken Dependencies** - ZAP requires Java and other dependencies
3. **Configuration Issues** - ZAP might not be properly configured
4. **Version Compatibility** - Different ZAP versions might have different CLI syntax

### Solutions with vxcontrol/kali-linux
1. **✅ ZAP Pre-installed** - Latest stable version ready to use
2. **✅ All Dependencies Met** - Java, Python, and all required libraries included
3. **✅ Proper Configuration** - ZAP is configured for headless operation
4. **✅ Consistent Version** - Same ZAP version across all runs
5. **✅ Optimized for Automation** - Configured for automated security testing

## Setup Instructions

### Step 1: Pull the Image
```bash
docker pull vxcontrol/kali-linux:latest
```

### Step 2: Verify Tools Are Available
```bash
# Test ZAP CLI
docker run --rm vxcontrol/kali-linux:latest zap-cli --version

# Test other tools
docker run --rm vxcontrol/kali-linux:latest nmap --version
docker run --rm vxcontrol/kali-linux:latest sqlmap --version
docker run --rm vxcontrol/kali-linux:latest nikto -Version
```

### Step 3: Restart PentAGI Services
```bash
# Stop current services
docker-compose down

# Start with new configuration
docker-compose up -d

# Verify services are running
docker-compose ps
```

## Available Security Tools in vxcontrol/kali-linux

### Network Reconnaissance
- **nmap** - Network mapper and port scanner
- **masscan** - Fast port scanner
- **amass** - Comprehensive asset discovery
- **subfinder** - Subdomain discovery
- **theharvester** - Information gathering
- **dnsrecon** - DNS reconnaissance
- **fierce** - Domain scanner

### Web Application Testing
- **zap-cli** - OWASP ZAP command line interface
- **nikto** - Web server scanner
- **sqlmap** - SQL injection testing
- **gobuster** - Directory and file brute-forcer
- **dirb** - Web content scanner
- **wfuzz** - Web application fuzzer
- **nuclei** - Vulnerability scanner

### Password Attacks
- **hydra** - Network logon cracker
- **john** - Password cracker
- **hashcat** - Advanced password recovery
- **medusa** - Brute force authentication cracker

### Exploitation & Post-Exploitation
- **metasploit** - Exploitation framework
- **msfvenom** - Payload generator
- **searchsploit** - Exploit database search

## How PentAGI Uses the Default Image

### Automatic Tool Detection
When `DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol/kali-linux:latest` is set:

1. **Pentester Agent** knows all tools are available
2. **No installation prompts** - Tools are ready to use
3. **Optimized prompts** - Agent uses advanced tool features
4. **Faster execution** - No time wasted on setup

### Template Behavior
The pentester template includes logic:
```go
{{if .IsDefaultDockerImage}}
<availability>All tools pre-installed and current in vxcontrol/kali-linux image</availability>
{{else}}
<availability>Verify tool availability before use. Install missing tools if needed in current image</availability>
{{end}}
```

This means:
- **With vxcontrol image**: Agent assumes all tools are available
- **With other images**: Agent checks and installs tools as needed

## Benefits for Your Reports

### Enhanced Reconnaissance
With reliable tools, your reports will automatically include:
- **More open ports discovered** (reliable nmap scans)
- **Better subdomain enumeration** (subfinder, amass working properly)
- **Comprehensive vulnerability scanning** (nuclei, nikto, ZAP working)

### Improved Vulnerability Detection
- **ZAP CLI working properly** means better web app security testing
- **SQLmap reliability** ensures SQL injection testing works
- **All tools coordinated** for comprehensive assessments

## Troubleshooting

### If Image Pull Fails
```bash
# Try with explicit registry
docker pull docker.io/vxcontrol/kali-linux:latest

# Or build custom image if needed
docker build -t custom-pentest-image .
```

### If Tools Still Not Found
1. Check Docker is running: `docker info`
2. Verify image is pulled: `docker images | grep vxcontrol`
3. Test tool in container: `docker run --rm vxcontrol/kali-linux:latest which zap-cli`

### Alternative Images
If vxcontrol/kali-linux is not available, you can use:
```bash
# Kali Linux official image (requires tool installation)
DOCKER_DEFAULT_IMAGE_FOR_PENTEST=kalilinux/kali-rolling:latest

# ParrotOS Security image
DOCKER_DEFAULT_IMAGE_FOR_PENTEST=parrotsec/security:latest

# Custom built image with your tools
DOCKER_DEFAULT_IMAGE_FOR_PENTEST=mycompany/pentest-tools:latest
```

## Custom Image Creation (Optional)

If you want to create your own image with specific tools:

```dockerfile
FROM kalilinux/kali-rolling:latest

# Update and install tools
RUN apt-get update && apt-get install -y \
    zaproxy \
    nmap \
    sqlmap \
    nikto \
    gobuster \
    subfinder \
    nuclei \
    && rm -rf /var/lib/apt/lists/*

# Configure ZAP for headless operation
RUN echo "#!/bin/bash\nzaproxy -cmd \"\$@\"" > /usr/local/bin/zap-cli \
    && chmod +x /usr/local/bin/zap-cli

# Set working directory
WORKDIR /workspace

CMD ["/bin/bash"]
```

Build and use:
```bash
docker build -t my-pentest-image .
# Update .env
DOCKER_DEFAULT_IMAGE_FOR_PENTEST=my-pentest-image:latest
```

## Verification Steps

After configuration, verify everything works:

### 1. Test ZAP CLI
```bash
# Should work without errors
docker run --rm vxcontrol/kali-linux:latest zap-cli status
```

### 2. Test in PentAGI
1. Start a new penetration test
2. Ask the agent to "scan the target with ZAP"
3. Verify no tool installation errors occur

### 3. Check Report Quality
- Reports should now include ZAP scan results
- Open ports section should be populated
- Subdomain discovery should work reliably

## Summary

By setting `DOCKER_DEFAULT_IMAGE_FOR_PENTEST=vxcontrol/kali-linux:latest`:

✅ **ZAP CLI issues resolved** - Tool is pre-installed and configured
✅ **All security tools available** - No more "command not found" errors
✅ **Faster assessments** - No time wasted on tool installation
✅ **Better reports** - More comprehensive scanning results
✅ **Consistent environment** - Same tools across all tests

This configuration change should completely resolve your ZAP CLI issues and significantly improve the reliability and quality of your security assessments.
