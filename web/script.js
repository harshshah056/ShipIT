// Toggle service configurations
document.getElementById('enableFrontend').addEventListener('change', function(e) {
    const config = document.getElementById('frontendConfig');
    if (e.target.checked) {
        config.classList.remove('disabled');
    } else {
        config.classList.add('disabled');
    }
});

document.getElementById('enableBackend').addEventListener('change', function(e) {
    const config = document.getElementById('backendConfig');
    if (e.target.checked) {
        config.classList.remove('disabled');
    } else {
        config.classList.add('disabled');
    }
});

document.getElementById('enableDatabase').addEventListener('change', function(e) {
    const config = document.getElementById('databaseConfig');
    if (e.target.checked) {
        config.style.display = 'block';
    } else {
        config.style.display = 'none';
    }
});

document.getElementById('enableRemote').addEventListener('change', function(e) {
    const config = document.getElementById('remoteConfig');
    if (e.target.checked) {
        config.style.display = 'block';
    } else {
        config.style.display = 'none';
    }
});

document.getElementById('authMethod').addEventListener('change', function(e) {
    const sshKeyConfig = document.getElementById('sshKeyConfig');
    const passwordConfig = document.getElementById('passwordConfig');

    if (e.target.value === 'ssh_key') {
        sshKeyConfig.style.display = 'block';
        passwordConfig.style.display = 'none';
    } else if (e.target.value === 'password') {
        sshKeyConfig.style.display = 'none';
        passwordConfig.style.display = 'block';
    } else {
        sshKeyConfig.style.display = 'none';
        passwordConfig.style.display = 'none';
    }
});

// Tab switching
function showTab(tabName) {
    const tabs = document.querySelectorAll('.tab-btn');
    const contents = document.querySelectorAll('.output-content');

    tabs.forEach(tab => tab.classList.remove('active'));
    contents.forEach(content => content.style.display = 'none');

    event.target.classList.add('active');
    document.getElementById(tabName + 'Output').style.display = 'block';
}

// Clear output
function clearOutput() {
    if (confirm('Clear all output?')) {
        document.getElementById('resultsContent').textContent = '';
        document.getElementById('yamlContent').textContent = '';
        document.getElementById('outputSection').style.display = 'none';
    }
}

// Download logs
function downloadLogs() {
    const content = document.getElementById('resultsContent').textContent;
    if (!content) {
        alert('No logs to download');
        return;
    }

    const blob = new Blob([content], { type: 'text/plain' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = `shipit-deployment-${new Date().toISOString()}.log`;
    document.body.appendChild(a);
    a.click();
    document.body.removeChild(a);
    URL.revokeObjectURL(url);
}

// Generate YAML configuration
function generateYAML() {
    const config = collectFormData();
    
    if (!validateConfig(config)) {
        return;
    }
    
    const yaml = buildYAML(config);
    
    document.getElementById('yamlContent').textContent = yaml;
    document.getElementById('outputSection').style.display = 'block';
    showTab('yaml');
    
    // Scroll to output
    document.getElementById('outputSection').scrollIntoView({ behavior: 'smooth' });
}

// Test deployment (REAL - calls backend API)
async function testDeployment() {
    const config = collectFormData();

    if (!validateConfig(config)) {
        return;
    }

    document.getElementById('outputSection').style.display = 'block';

    // Switch to results tab
    document.querySelectorAll('.tab-btn').forEach(tab => tab.classList.remove('active'));
    document.querySelectorAll('.tab-btn')[0].classList.add('active');
    document.getElementById('yamlOutput').style.display = 'none';
    document.getElementById('resultsOutput').style.display = 'block';

    const resultsContent = document.getElementById('resultsContent');
    resultsContent.textContent = '';

    // Scroll to output
    document.getElementById('outputSection').scrollIntoView({ behavior: 'smooth' });

    // Call real API
    await runRealDeployment(config, resultsContent);
}

// Collect form data
function collectFormData() {
    const config = {
        projectName: document.getElementById('projectName').value.trim(),
        domain: document.getElementById('domain').value.trim(),
        frontend: null,
        backend: null,
        database: null,
        remote: null
    };

    if (document.getElementById('enableFrontend').checked) {
        config.frontend = {
            repo: document.getElementById('frontendRepo').value.trim(),
            branch: document.getElementById('frontendBranch').value.trim(),
            port: parseInt(document.getElementById('frontendPort').value),
            stack: document.getElementById('frontendStack').value
        };
    }

    if (document.getElementById('enableBackend').checked) {
        config.backend = {
            repo: document.getElementById('backendRepo').value.trim(),
            branch: document.getElementById('backendBranch').value.trim(),
            port: parseInt(document.getElementById('backendPort').value),
            stack: document.getElementById('backendStack').value
        };
    }

    if (document.getElementById('enableDatabase').checked) {
        config.database = {
            enabled: true,
            dbName: document.getElementById('dbName').value.trim(),
            dbUser: document.getElementById('dbUser').value.trim(),
            dbPassword: document.getElementById('dbPassword').value.trim()
        };
    }

    if (document.getElementById('enableRemote').checked) {
        const authMethod = document.getElementById('authMethod').value;
        config.remote = {
            enabled: true,
            host: document.getElementById('remoteHost').value.trim(),
            port: parseInt(document.getElementById('remotePort').value),
            user: document.getElementById('remoteUser').value.trim(),
            authMethod: authMethod
        };

        if (authMethod === 'ssh_key') {
            config.remote.sshKeyPath = document.getElementById('sshKeyPath').value.trim();
        } else if (authMethod === 'password') {
            config.remote.password = document.getElementById('remotePassword').value.trim();
        }

        const workspace = document.getElementById('remoteWorkspace').value.trim();
        if (workspace) {
            config.remote.workspace = workspace;
        }
    }

    return config;
}

// Validate configuration
function validateConfig(config) {
    if (!config.projectName) {
        alert('❌ Project name is required');
        return false;
    }

    if (!config.domain) {
        alert('❌ Domain is required');
        return false;
    }

    if (!config.frontend && !config.backend) {
        alert('❌ At least one service (frontend or backend) is required');
        return false;
    }

    if (config.frontend && !config.frontend.repo) {
        alert('❌ Frontend repository URL is required');
        return false;
    }

    if (config.backend && !config.backend.repo) {
        alert('❌ Backend repository URL is required');
        return false;
    }

    if (config.frontend && config.backend && config.frontend.port === config.backend.port) {
        alert('❌ Frontend and backend ports must be different');
        return false;
    }

    if (config.database) {
        if (!config.database.dbName || !config.database.dbUser || !config.database.dbPassword) {
            alert('❌ All database fields are required when database is enabled');
            return false;
        }
    }

    if (config.remote) {
        if (!config.remote.host) {
            alert('❌ Remote host is required when remote deployment is enabled');
            return false;
        }

        if (!config.remote.user) {
            alert('❌ Remote SSH user is required when remote deployment is enabled');
            return false;
        }

        if (config.remote.authMethod === 'ssh_key' && !config.remote.sshKeyPath) {
            alert('❌ SSH key path is required when using SSH key authentication');
            return false;
        }

        if (config.remote.authMethod === 'password' && !config.remote.password) {
            alert('❌ Password is required when using password authentication');
            return false;
        }
    }

    return true;
}

// Build YAML string
function buildYAML(config) {
    let yaml = `project_name: ${config.projectName}\n`;
    yaml += `domain: ${config.domain}\n`;

    if (config.remote) {
        yaml += `\nremote:\n`;
        yaml += `  enabled: true\n`;
        yaml += `  host: ${config.remote.host}\n`;
        yaml += `  port: ${config.remote.port}\n`;
        yaml += `  user: ${config.remote.user}\n`;
        yaml += `  auth_method: ${config.remote.authMethod}\n`;

        if (config.remote.authMethod === 'ssh_key') {
            yaml += `  ssh_key_path: ${config.remote.sshKeyPath}\n`;
        } else if (config.remote.authMethod === 'password') {
            yaml += `  password: ${config.remote.password}\n`;
        }

        if (config.remote.workspace) {
            yaml += `  workspace: ${config.remote.workspace}\n`;
        }
    }

    if (config.frontend) {
        yaml += `\nfrontend:\n`;
        yaml += `  repo: ${config.frontend.repo}\n`;
        yaml += `  port: ${config.frontend.port}\n`;
    }

    if (config.backend) {
        yaml += `\nbackend:\n`;
        yaml += `  repo: ${config.backend.repo}\n`;
        yaml += `  port: ${config.backend.port}\n`;
    }

    if (config.database) {
        yaml += `\ndatabase:\n`;
        yaml += `  enabled: true\n`;
        yaml += `  db_name: ${config.database.dbName}\n`;
        yaml += `  db_user: ${config.database.dbUser}\n`;
        yaml += `  db_password: ${config.database.dbPassword}\n`;
    }

    return yaml;
}

// Simulate deployment process
async function simulateDeployment(config, outputElement) {
    const steps = [];

    // Phase 1-2: Configuration
    steps.push({
        phase: 'Phase 1-2: Configuration Parsing & Validation',
        tasks: [
            { name: 'Parse configuration', duration: 300 },
            { name: 'Validate project settings', duration: 200 },
            { name: 'Validate service configurations', duration: 200 }
        ]
    });

    // Phase 3: Repository Management
    const repoTasks = [];
    if (config.frontend) {
        repoTasks.push({ name: `Clone frontend: ${config.frontend.repo}`, duration: 800 });
    }
    if (config.backend) {
        repoTasks.push({ name: `Clone backend: ${config.backend.repo}`, duration: 800 });
    }

    if (repoTasks.length > 0) {
        steps.push({
            phase: 'Phase 3: Repository Management',
            tasks: repoTasks
        });
    }

    // Phase 4: Stack Detection
    const detectionTasks = [];
    if (config.frontend) {
        const stack = config.frontend.stack === 'auto' ? 'Node.js (auto-detected)' : config.frontend.stack;
        detectionTasks.push({ name: `Detect frontend stack: ${stack}`, duration: 300 });
    }
    if (config.backend) {
        const stack = config.backend.stack === 'auto' ? 'Java Maven (auto-detected)' : config.backend.stack;
        detectionTasks.push({ name: `Detect backend stack: ${stack}`, duration: 300 });
    }

    if (detectionTasks.length > 0) {
        steps.push({
            phase: 'Phase 4: Stack Detection',
            tasks: detectionTasks
        });
    }

    // Phase 5: Dockerfile Generation
    const dockerfileTasks = [];
    if (config.frontend && config.frontend.stack !== 'custom') {
        dockerfileTasks.push({ name: 'Generate frontend Dockerfile', duration: 400 });
    }
    if (config.backend && config.backend.stack !== 'custom') {
        dockerfileTasks.push({ name: 'Generate backend Dockerfile', duration: 400 });
    }

    if (dockerfileTasks.length > 0) {
        steps.push({
            phase: 'Phase 5: Dockerfile Generation',
            tasks: dockerfileTasks
        });
    }

    // Execute all steps
    let output = '';

    for (const step of steps) {
        output += `\n╔══════════════════════════════════════════════════════════════╗\n`;
        output += `║ ${step.phase.padEnd(60)} ║\n`;
        output += `╚══════════════════════════════════════════════════════════════╝\n\n`;
        outputElement.textContent = output;

        for (const task of step.tasks) {
            output += `⏳ ${task.name}...\n`;
            outputElement.textContent = output;
            await sleep(task.duration);

            // Replace last line with success
            const lines = output.split('\n');
            lines[lines.length - 2] = `✅ ${task.name}`;
            output = lines.join('\n');
            outputElement.textContent = output;
        }

        output += '\n';
    }

    // Summary
    output += `\n╔══════════════════════════════════════════════════════════════╗\n`;
    output += `║                  Test Complete! ✅                           ║\n`;
    output += `╚══════════════════════════════════════════════════════════════╝\n\n`;

    output += `📊 Summary:\n`;
    output += `━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n`;
    output += `  Project: ${config.projectName}\n`;
    output += `  Domain: ${config.domain}\n`;

    if (config.frontend) {
        output += `  Frontend: ${config.frontend.stack} (port ${config.frontend.port})\n`;
    }
    if (config.backend) {
        output += `  Backend: ${config.backend.stack} (port ${config.backend.port})\n`;
    }
    if (config.database) {
        output += `  Database: MySQL (${config.database.dbName})\n`;
    }

    output += `\n✅ All phases (1-5) completed successfully!\n`;
    output += `\n📝 Note: This is a simulation. Actual deployment would:\n`;
    output += `   • Clone real repositories\n`;
    output += `   • Detect actual stack types\n`;
    output += `   • Generate production Dockerfiles\n`;
    output += `   • Build and deploy containers (Phase 6+)\n`;

    outputElement.textContent = output;
}

// Helper function for delays
function sleep(ms) {
    return new Promise(resolve => setTimeout(resolve, ms));
}

// Run REAL deployment via API with live streaming
async function runRealDeployment(config, outputElement) {
    let output = '╔══════════════════════════════════════════════════════════════╗\n';
    output += '║              REAL DEPLOYMENT TEST (LIVE)                    ║\n';
    output += '╚══════════════════════════════════════════════════════════════╝\n\n';
    outputElement.textContent = output;

    const files = {};
    let currentPhase = '';

    try {
        // Prepare request
        const request = {
            projectName: config.projectName,
            domain: config.domain,
            frontend: config.frontend,
            backend: config.backend,
            database: config.database
        };

        output += '📡 Connecting to deployment stream...\n\n';
        outputElement.textContent = output;

        // Call streaming API
        const response = await fetch('/api/deploy/stream', {
            method: 'POST',
            headers: {
                'Content-Type': 'application/json',
            },
            body: JSON.stringify(request)
        });

        if (!response.ok) {
            throw new Error(`HTTP error! status: ${response.status}`);
        }

        const reader = response.body.getReader();
        const decoder = new TextDecoder();
        let buffer = '';

        while (true) {
            const { done, value } = await reader.read();

            if (done) break;

            buffer += decoder.decode(value, { stream: true });
            const lines = buffer.split('\n');
            buffer = lines.pop(); // Keep incomplete line in buffer

            for (const line of lines) {
                if (line.startsWith('data: ')) {
                    const data = line.substring(6);
                    try {
                        const msg = JSON.parse(data);

                        if (msg.type === 'phase') {
                            currentPhase = msg.phase;
                            output += `\n╔══════════════════════════════════════════════════════════════╗\n`;
                            output += `║ ${msg.phase.padEnd(60)} ║\n`;
                            output += `╚══════════════════════════════════════════════════════════════╝\n\n`;
                        } else if (msg.type === 'task') {
                            output += `${msg.task}\n`;
                        } else if (msg.type === 'file') {
                            files[msg.file] = msg.content;
                        } else if (msg.type === 'complete') {
                            output += `\n${msg.task}\n`;
                        } else if (msg.type === 'error') {
                            output += `\n❌ ERROR: ${msg.error}\n`;
                        }

                        outputElement.textContent = output;
                        // Auto-scroll to bottom
                        outputElement.scrollTop = outputElement.scrollHeight;
                    } catch (e) {
                        console.error('Failed to parse SSE message:', e);
                    }
                }
            }
        }

        // Display generated files
        if (Object.keys(files).length > 0) {
            output += '\n\n╔══════════════════════════════════════════════════════════════╗\n';
            output += '║              GENERATED FILES                                ║\n';
            output += '╚══════════════════════════════════════════════════════════════╝\n\n';

            for (const [filename, content] of Object.entries(files)) {
                output += `┌─────────────────────────────────────────────────────────────┐\n`;
                output += `│ ${filename.padEnd(59)} │\n`;
                output += `└─────────────────────────────────────────────────────────────┘\n`;
                output += content + '\n\n';
            }
        }

        // Summary
        output += '\n📋 Summary:\n';
        output += '━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n';
        output += `  Project: ${config.projectName}\n`;
        output += `  Domain: ${config.domain}\n`;

        if (config.frontend) {
            output += `  Frontend: ${config.frontend.stack} (port ${config.frontend.port})\n`;
            output += `    Repo: ${config.frontend.repo}\n`;
        }
        if (config.backend) {
            output += `  Backend: ${config.backend.stack} (port ${config.backend.port})\n`;
            output += `    Repo: ${config.backend.repo}\n`;
        }
        if (config.database) {
            output += `  Database: MySQL (${config.database.dbName})\n`;
        }

        output += '\n📁 Files Location:\n';
        output += `   /tmp/shipit-web/${config.projectName}/\n`;

        outputElement.textContent = output;

    } catch (error) {
        output += `\n\n❌ ERROR: ${error.message}\n`;
        output += '\n💡 Troubleshooting:\n';
        output += '   • Make sure the backend server is running\n';
        output += '   • Check if the repository URL is correct\n';
        output += '   • For private repos, ensure SSH keys are set up\n';
        output += '   • See PRIVATE_REPO_SETUP.md for authentication help\n';
        outputElement.textContent = output;
    }
}

