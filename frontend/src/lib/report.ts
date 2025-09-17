import { createElement } from 'react';
import { renderToString } from 'react-dom/server';
// @ts-ignore - html2pdf.js doesn't have types
import html2pdf from 'html2pdf.js';
import GithubSlugger from 'github-slugger';

import Markdown from '@/components/Markdown';
import type { TaskFragmentFragment, FlowFragmentFragment } from '@/graphql/types';
import { StatusType } from '@/graphql/types';
import { Log } from './log';

// Helper function to get emoji for status
const getStatusEmoji = (status: StatusType): string => {
    switch (status) {
        case StatusType.Created:
            return '📝';
        case StatusType.Failed:
            return '❌';
        case StatusType.Finished:
            return '✅';
        case StatusType.Running:
            return '⚡';
        case StatusType.Waiting:
            return '⏳';
        default:
            return '📝';
    }
};

// Helper function to shift markdown headers by specified levels
const shiftMarkdownHeaders = (text: string, shiftBy: number): string => {
    return text.replace(/^(#{1,6})\s+(.+)$/gm, (match, hashes, content) => {
        const currentLevel = hashes.length;
        const newLevel = Math.min(currentLevel + shiftBy, 6); // Max level is 6
        const newHashes = '#'.repeat(newLevel);
        return `${newHashes} ${content}`;
    });
};

// Helper function to create anchor link from text using the same algorithm as rehype-slug
const createAnchor = (text: string): string => {
    const slugger = new GithubSlugger();
    return slugger.slug(text);
};

// Helper function to extract reconnaissance data from task results
const extractReconData = (tasks: TaskFragmentFragment[]): { ports: string[], subdomains: string[] } => {
    const ports: Set<string> = new Set();
    const subdomains: Set<string> = new Set();
    
    tasks.forEach(task => {
        const content = `${task.input || ''} ${task.result || ''}`.toLowerCase();
        
        // Extract open ports from nmap/masscan results
        const portMatches = content.match(/(?:port\s+)?(\d+)\/(?:tcp|udp)(?:\s+open)?/gi);
        if (portMatches) {
            portMatches.forEach(match => {
                const portNum = match.match(/(\d+)/);
                if (portNum && portNum[1]) ports.add(portNum[1]);
            });
        }
        
        // Extract subdomains from various tool outputs
        const subdomainMatches = content.match(/(?:[a-zA-Z0-9][-a-zA-Z0-9]*\.)+[a-zA-Z]{2,}/g);
        if (subdomainMatches) {
            subdomainMatches.forEach(subdomain => {
                // Filter out common false positives and ensure it looks like a real subdomain
                if (subdomain.includes('.') && 
                    !subdomain.match(/^\d+\.\d+\.\d+\.\d+$/) && // Not an IP
                    !subdomain.includes('example.') &&
                    !subdomain.includes('test.') &&
                    subdomain.length > 3) {
                    subdomains.add(subdomain.toLowerCase());
                }
            });
        }
        
        // Check subtasks as well
        if (task.subtasks) {
            task.subtasks.forEach(subtask => {
                const subtaskContent = `${subtask.description || ''} ${subtask.result || ''}`.toLowerCase();
                
                const subtaskPortMatches = subtaskContent.match(/(?:port\s+)?(\d+)\/(?:tcp|udp)(?:\s+open)?/gi);
                if (subtaskPortMatches) {
                    subtaskPortMatches.forEach(match => {
                        const portNum = match.match(/(\d+)/);
                        if (portNum && portNum[1]) ports.add(portNum[1]);
                    });
                }
                
                const subtaskSubdomainMatches = subtaskContent.match(/(?:[a-zA-Z0-9][-a-zA-Z0-9]*\.)+[a-zA-Z]{2,}/g);
                if (subtaskSubdomainMatches) {
                    subtaskSubdomainMatches.forEach(subdomain => {
                        if (subdomain.includes('.') && 
                            !subdomain.match(/^\d+\.\d+\.\d+\.\d+$/) &&
                            !subdomain.includes('example.') &&
                            !subdomain.includes('test.') &&
                            subdomain.length > 3) {
                            subdomains.add(subdomain.toLowerCase());
                        }
                    });
                }
            });
        }
    });
    
    return {
        ports: Array.from(ports).sort((a, b) => parseInt(a) - parseInt(b)),
        subdomains: Array.from(subdomains).sort()
    };
};

// Helper function to format vulnerability findings in a user-friendly way
const formatVulnerabilitySection = (tasks: TaskFragmentFragment[]): string => {
    const vulnerabilities: Array<{
        title: string;
        severity: string;
        description: string;
        impact: string;
        recommendation: string;
    }> = [];
    
    tasks.forEach(task => {
        const content = `${task.result || ''}`.toLowerCase();
        
        // Detect SQL Injection
        if (content.includes('sql injection') || content.includes('sqlmap') || content.includes('boolean-based blind')) {
            vulnerabilities.push({
                title: 'SQL Injection',
                severity: 'High',
                description: 'The application is vulnerable to SQL injection attacks that allow attackers to manipulate database queries.',
                impact: 'Attackers can extract sensitive data, modify database contents, or gain unauthorized access to the system.',
                recommendation: 'Use parameterized queries, input validation, and ORM frameworks to prevent SQL injection.'
            });
        }
        
        // Detect XSS
        if (content.includes('xss') || content.includes('cross-site scripting')) {
            vulnerabilities.push({
                title: 'Cross-Site Scripting (XSS)',
                severity: 'Medium',
                description: 'The application may be vulnerable to XSS attacks that allow malicious script execution.',
                impact: 'Attackers can steal user sessions, redirect users to malicious sites, or modify page content.',
                recommendation: 'Implement proper input validation, output encoding, and Content Security Policy (CSP).'
            });
        }
        
        // Detect CSRF
        if (content.includes('csrf') || content.includes('cross-site request forgery')) {
            vulnerabilities.push({
                title: 'Cross-Site Request Forgery (CSRF)',
                severity: 'Medium',
                description: 'The application lacks proper CSRF protection mechanisms.',
                impact: 'Attackers can trick users into performing unintended actions on the application.',
                recommendation: 'Implement CSRF tokens and validate them on all state-changing requests.'
            });
        }
        
        // Detect Command Injection
        if (content.includes('command injection') || content.includes('code injection')) {
            vulnerabilities.push({
                title: 'Command Injection',
                severity: 'Critical',
                description: 'The application is vulnerable to command injection attacks.',
                impact: 'Attackers can execute arbitrary commands on the server, potentially gaining full system control.',
                recommendation: 'Avoid system calls with user input. Use input validation and sanitization.'
            });
        }
    });
    
    if (vulnerabilities.length === 0) {
        return '## 🔍 Security Assessment Results\n\n✅ **No critical vulnerabilities were identified during the assessment.**\n\nThe application appears to have good security practices in place. Continue regular security assessments to maintain this security posture.\n\n---\n\n';
    }
    
    let vulnSection = '## 🔍 Identified Vulnerabilities\n\n';
    
    vulnerabilities.forEach((vuln, index) => {
        const severityEmoji = vuln.severity === 'Critical' ? '🔴' : vuln.severity === 'High' ? '🟠' : '🟡';
        
        vulnSection += `### ${severityEmoji} ${vuln.title} (${vuln.severity})\n\n`;
        vulnSection += `**Description:** ${vuln.description}\n\n`;
        vulnSection += `**Impact:** ${vuln.impact}\n\n`;
        vulnSection += `**Recommendation:** ${vuln.recommendation}\n\n`;
        
        if (index < vulnerabilities.length - 1) {
            vulnSection += '---\n\n';
        }
    });
    
    return vulnSection + '\n---\n\n';
};

// Helper function to generate table of contents
const generateTableOfContents = (tasks: TaskFragmentFragment[], flow?: FlowFragmentFragment | null): string => {
    let toc = '';
    
    // Add flow header as H1 if flow data is available
    if (flow) {
        const flowEmoji = getStatusEmoji(flow.status);
        toc = `# ${flowEmoji} ${flow.title}\n\n`;
    }
    
    if (!tasks || tasks.length === 0) {
        return toc;
    }

    // Add executive summary and reconnaissance sections to TOC
    toc += '## 📋 Table of Contents\n\n';
    toc += '- [📊 Executive Summary](#-executive-summary)\n';
    toc += '- [🔍 Reconnaissance Data](#-reconnaissance-data)\n';
    toc += '  - [Open Ports](#open-ports)\n';
    toc += '  - [Discovered Subdomains](#discovered-subdomains)\n';
    toc += '- [🔍 Security Assessment Results](#-security-assessment-results)\n';
    toc += '- [📝 Detailed Testing Activities](#-detailed-testing-activities)\n';

    const sortedTasks = [...tasks].sort((a, b) => +a.id - +b.id);

    sortedTasks.forEach((task) => {
        const taskEmoji = getStatusEmoji(task.status);
        const taskTitle = `${taskEmoji} ${task.title}`;
        // Create anchor from the same text that will be used in the heading (without ID numbers)
        const taskAnchor = createAnchor(`${taskEmoji} ${task.title}`);
        
        toc += `  - [${taskTitle}](#${taskAnchor})\n`;

        // Add subtasks to TOC
        if (task.subtasks && task.subtasks.length > 0) {
            const sortedSubtasks = [...task.subtasks].sort((a, b) => +a.id - +b.id);
            
            sortedSubtasks.forEach((subtask) => {
                const subtaskEmoji = getStatusEmoji(subtask.status);
                const subtaskTitle = `${subtaskEmoji} ${subtask.title}`;
                // Create anchor from the same text that will be used in the heading (without ID numbers)
                const subtaskAnchor = createAnchor(`${subtaskEmoji} ${subtask.title}`);
                toc += `    - [${subtaskTitle}](#${subtaskAnchor})\n`;
            });
        }
    });

    return toc + '\n---\n\n';
};

// Helper function to generate report content
export const generateReport = (tasks: TaskFragmentFragment[], flow?: FlowFragmentFragment | null): string => {
    if (!tasks || tasks.length === 0) {
        if (flow) {
            const flowEmoji = getStatusEmoji(flow.status);
            return `# ${flowEmoji} ${flow.title}\n\nNo tasks available for this flow.`;
        }
        return 'No tasks available for this flow.';
    }

    const sortedTasks = [...tasks].sort((a, b) => +a.id - +b.id);
    
    // Generate table of contents with flow header
    let report = generateTableOfContents(tasks, flow);

    // Add executive summary
    const completedTasks = sortedTasks.filter(task => task.status === StatusType.Finished).length;
    const totalTasks = sortedTasks.length;
    const successRate = totalTasks > 0 ? ((completedTasks / totalTasks) * 100).toFixed(1) : '0';
    
    report += `## 📊 Executive Summary\n\n`;
    report += `This report summarizes the security assessment conducted on the target system. `;
    report += `A total of **${totalTasks}** testing activities were performed, with **${completedTasks}** completed successfully (${successRate}% completion rate).\n\n`;
    report += `### Key Highlights:\n`;
    report += `- **Testing Activities:** ${totalTasks}\n`;
    report += `- **Completion Rate:** ${successRate}%\n`;
    report += `- **Assessment Status:** ${completedTasks === totalTasks ? 'Complete' : 'In Progress'}\n\n`;
    report += `---\n\n`;

    // Extract and add reconnaissance data
    const reconData = extractReconData(sortedTasks);
    
    report += `## 🔍 Reconnaissance Data\n\n`;
    report += `The following information was gathered during the reconnaissance phase of the assessment.\n\n`;
    
    // Add open ports section
    report += `### Open Ports\n\n`;
    if (reconData.ports.length > 0) {
        report += `The following open ports were discovered on the target system:\n\n`;
        reconData.ports.forEach(port => {
            // Add common service descriptions for well-known ports
            const serviceDesc = getPortDescription(port);
            report += `- **Port ${port}** - ${serviceDesc}\n`;
        });
        report += `\n**Total Open Ports:** ${reconData.ports.length}\n\n`;
    } else {
        report += `No open ports were explicitly identified in the current assessment.\n\n`;
    }
    
    // Add subdomains section
    report += `### Discovered Subdomains\n\n`;
    if (reconData.subdomains.length > 0) {
        report += `The following subdomains were discovered during the assessment:\n\n`;
        reconData.subdomains.forEach(subdomain => {
            report += `- \`${subdomain}\`\n`;
        });
        report += `\n**Total Subdomains:** ${reconData.subdomains.length}\n\n`;
    } else {
        report += `No additional subdomains were identified in the current assessment.\n\n`;
    }
    
    report += `---\n\n`;

    // Add vulnerability assessment section
    report += formatVulnerabilitySection(sortedTasks);

    // Add detailed testing activities
    report += `## 📝 Detailed Testing Activities\n\n`;
    report += `The following sections detail each testing activity performed during the assessment.\n\n`;

    sortedTasks.forEach((task, taskIndex) => {
        // Add task title with status emoji (removed ID numbers)
        const taskEmoji = getStatusEmoji(task.status);
        report += `### ${taskEmoji} ${task.title}\n\n`;

        // Add task description/input in a more user-friendly way
        if (task.input?.trim()) {
            report += `**Objective:** ${task.input.replace(/^#+\s*/gm, '').trim()}\n\n`;
        }

        // Add task result if not empty
        if (task.result?.trim()) {
            report += `**Results:**\n\n${formatTaskResult(task.result)}\n\n`;
        }

        // Add subtasks with better formatting
        if (task.subtasks && task.subtasks.length > 0) {
            const sortedSubtasks = [...task.subtasks].sort((a, b) => +a.id - +b.id);
            
            if (sortedSubtasks.length > 0) {
                report += `**Sub-activities:**\n\n`;
                
                sortedSubtasks.forEach((subtask) => {
                    const subtaskEmoji = getStatusEmoji(subtask.status);
                    report += `#### ${subtaskEmoji} ${subtask.title}\n\n`;

                    // Add subtask description
                    if (subtask.description?.trim()) {
                        report += `${subtask.description}\n\n`;
                    }

                    // Add subtask result
                    if (subtask.result?.trim()) {
                        report += `${formatTaskResult(subtask.result)}\n\n`;
                    }
                });
            }
        }

        // Add separator between tasks (except for the last one)
        if (taskIndex < sortedTasks.length - 1) {
            report += '---\n\n';
        }
    });

    return report.trim();
};

// Helper function to get port descriptions
const getPortDescription = (port: string): string => {
    const portDescriptions: { [key: string]: string } = {
        '21': 'FTP (File Transfer Protocol)',
        '22': 'SSH (Secure Shell)',
        '23': 'Telnet',
        '25': 'SMTP (Email)',
        '53': 'DNS (Domain Name System)',
        '80': 'HTTP (Web Server)',
        '110': 'POP3 (Email)',
        '143': 'IMAP (Email)',
        '443': 'HTTPS (Secure Web Server)',
        '993': 'IMAPS (Secure Email)',
        '995': 'POP3S (Secure Email)',
        '3389': 'RDP (Remote Desktop)',
        '8080': 'HTTP Alternate (Web Server)',
        '8443': 'HTTPS Alternate (Secure Web Server)',
        '3306': 'MySQL Database',
        '5432': 'PostgreSQL Database',
        '1433': 'Microsoft SQL Server',
        '5984': 'CouchDB',
        '6379': 'Redis',
        '27017': 'MongoDB'
    };
    
    return portDescriptions[port] || 'Unknown Service';
};

// Helper function to format task results in a more readable way
const formatTaskResult = (result: string): string => {
    // Remove excessive markdown headers and clean up formatting
    let formatted = result.replace(/^#{4,}/gm, '###'); // Limit header depth
    
    // Convert bullet points to cleaner format
    formatted = formatted.replace(/^\* /gm, '• ');
    formatted = formatted.replace(/^- /gm, '• ');
    
    // Add line breaks for better readability
    formatted = formatted.replace(/\n{3,}/g, '\n\n');
    
    return formatted.trim();
};

export const generateFileName = (flow: FlowFragmentFragment): string => {
    const flowId = flow.id;
    let flowTitle = flow.title
        // Replace any invalid file name characters and whitespace with underscore
        .replace(/[^\w\s.-]/g, '_')
        // Replace spaces, non-breaking spaces, and line breaks with underscore
        .replace(/[\s\u00A0\u2000-\u200B\u2028\u2029\n\r\t]+/g, '_')
        // Convert to lowercase
        .toLowerCase()
        // Trim to 150 characters
        .substring(0, 150)
        // Remove trailing underscores
        .replace(/_+$/, '');
    
    // DATETIME in format YYYYMMDDHHMMSS
    const now = new Date();
    const year = now.getFullYear();
    const month = String(now.getMonth() + 1).padStart(2, '0');
    const day = String(now.getDate()).padStart(2, '0');
    const hours = String(now.getHours()).padStart(2, '0');
    const minutes = String(now.getMinutes()).padStart(2, '0');
    const seconds = String(now.getSeconds()).padStart(2, '0');
    
    const datetime = `${year}${month}${day}${hours}${minutes}${seconds}`;
    
    return `report_flow_${flowId}_${flowTitle}_${datetime}`;
};

// Helper function to download text content as file
export const downloadTextFile = (content: string, fileName: string, mimeType: string = 'text/plain'): void => {
    try {
        // Create blob with content
        const blob = new Blob([content], { type: mimeType });
        
        // Create temporary URL
        const url = URL.createObjectURL(blob);
        
        // Create temporary download link
        const link = document.createElement('a');
        link.href = url;
        link.download = fileName;
        link.style.display = 'none';
        
        // Add to DOM, click, and remove
        document.body.appendChild(link);
        link.click();
        document.body.removeChild(link);
        
        // Clean up URL
        URL.revokeObjectURL(url);
    } catch (error) {
        Log.error('Failed to download file:', error);
        throw error;
    }
};

// Helper function to copy text to clipboard
export const copyToClipboard = async (text: string): Promise<boolean> => {
    try {
        await navigator.clipboard.writeText(text);
        return true;
    } catch (error) {
        Log.error('Failed to copy to clipboard:', error);
        return false;
    }
};

// Helper function to convert markdown to HTML using our existing Markdown component
const convertMarkdownToHTML = (markdownContent: string): string => {
    // Use our existing Markdown component with light theme
    const markdownElement = createElement(Markdown, {
        children: markdownContent,
        className: 'prose prose-sm max-w-none' // Force light theme, no dark mode
    });
    
    // Render to HTML string
    const renderedHTML = renderToString(markdownElement);
    
    return renderedHTML;
};

// Get the current application's CSS styles for PDF
const getApplicationStyles = (): string => {
    // Extract styles from the current document
    const styleSheets = Array.from(document.styleSheets);
    let allStyles = '';
    
    try {
        styleSheets.forEach((styleSheet) => {
            try {
                if (styleSheet.cssRules) {
                    Array.from(styleSheet.cssRules).forEach((rule) => {
                        allStyles += rule.cssText + '\n';
                    });
                }
            } catch (e) {
                // Handle cross-origin stylesheets or other access issues
                console.warn('Could not access stylesheet rules:', e);
            }
        });
    } catch (error) {
        console.warn('Error extracting styles:', error);
    }
    
    // Add base PDF-specific styles
    const pdfSpecificStyles = `
        /* PDF-specific overrides */
        body {
            background: white !important;
            color: #374151 !important;
            font-size: 14px !important;
            line-height: 1.6 !important;
            padding: 20px !important;
            max-width: none !important;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif !important;
        }
        
        /* Ensure light theme for all elements */
        * {
            background-color: inherit !important;
            color: inherit !important;
        }
        
        /* Enhanced heading styles for better readability */
        h1 {
            color: #1f2937 !important;
            font-size: 28px !important;
            font-weight: 700 !important;
            margin-top: 24px !important;
            margin-bottom: 16px !important;
            border-bottom: 3px solid #3b82f6 !important;
            padding-bottom: 8px !important;
        }
        
        h2 {
            color: #374151 !important;
            font-size: 22px !important;
            font-weight: 600 !important;
            margin-top: 20px !important;
            margin-bottom: 12px !important;
            border-bottom: 2px solid #e5e7eb !important;
            padding-bottom: 6px !important;
        }
        
        h3 {
            color: #4b5563 !important;
            font-size: 18px !important;
            font-weight: 600 !important;
            margin-top: 16px !important;
            margin-bottom: 10px !important;
        }
        
        h4 {
            color: #6b7280 !important;
            font-size: 16px !important;
            font-weight: 500 !important;
            margin-top: 12px !important;
            margin-bottom: 8px !important;
        }
        
        /* Enhanced list styling */
        ul, ol {
            margin: 12px 0 !important;
            padding-left: 20px !important;
        }
        
        li {
            margin: 6px 0 !important;
            line-height: 1.5 !important;
        }
        
        /* Table of contents styling */
        .prose ul ul {
            margin-top: 4px !important;
            margin-bottom: 4px !important;
        }
        
        /* Code and inline elements */
        code {
            background: #f3f4f6 !important;
            color: #1f2937 !important;
            padding: 2px 4px !important;
            border-radius: 3px !important;
            font-family: 'SF Mono', Monaco, 'Cascadia Code', monospace !important;
        }
        
        pre {
            background: #f8f9fa !important;
            color: #212529 !important;
            border: 1px solid #e9ecef !important;
            border-radius: 6px !important;
            padding: 12px !important;
            margin: 12px 0 !important;
            overflow-x: auto !important;
        }
        
        /* Force light theme for code blocks */
        .hljs {
            background: #f8f9fa !important;
            color: #212529 !important;
            border: 1px solid #e9ecef !important;
            border-radius: 0.375rem !important;
        }
        
        /* Blockquote styling */
        blockquote {
            border-left: 4px solid #3b82f6 !important;
            background: #f8fafc !important;
            margin: 16px 0 !important;
            padding: 12px 16px !important;
            font-style: italic !important;
        }
        
        /* Table styling */
        table {
            width: 100% !important;
            border-collapse: collapse !important;
            margin: 16px 0 !important;
            border: 1px solid #e5e7eb !important;
        }
        
        th, td {
            border: 1px solid #e5e7eb !important;
            padding: 8px 12px !important;
            text-align: left !important;
        }
        
        th {
            background: #f9fafb !important;
            font-weight: 600 !important;
        }
        
        /* Horizontal rule styling */
        hr {
            border: none !important;
            border-top: 2px solid #e5e7eb !important;
            margin: 24px 0 !important;
        }
        
        /* Strong and emphasis */
        strong, b {
            font-weight: 600 !important;
        }
        
        em, i {
            font-style: italic !important;
        }
        
        /* Print optimizations */
        @media print {
            body {
                padding: 16px !important;
                font-size: 12px !important;
            }
            
            h1 {
                font-size: 24px !important;
            }
            
            h2 {
                font-size: 18px !important;
            }
            
            h3 {
                font-size: 16px !important;
            }
            
            h4 {
                font-size: 14px !important;
            }
            
            h1, h2, h3, h4, h5, h6 {
                break-after: avoid !important;
                page-break-after: avoid !important;
            }
            
            pre, blockquote, table {
                break-inside: avoid !important;
                page-break-inside: avoid !important;
            }
            
            /* Ensure tables don't break across pages */
            table {
                page-break-inside: avoid !important;
            }
            
            /* Keep vulnerability sections together */
            .vulnerability-section {
                page-break-inside: avoid !important;
            }
        }
            
            tr {
                break-inside: avoid !important;
                page-break-inside: avoid !important;
            }
        }
    `;
    
    return allStyles + pdfSpecificStyles;
};

// Helper function to create complete HTML document for PDF
const createPDFDocument = (htmlContent: string): string => {
    const styles = getApplicationStyles();
    
    return `
<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>PentAGI Report</title>
    <style>
        ${styles}
    </style>
</head>
<body>
    <div class="prose prose-sm max-w-none">
        ${htmlContent}
    </div>
</body>
</html>`;
};

// Base function to generate PDF with configurable output
const generatePDF = async (content: string, options: {
    filename?: string;
    outputType: 'save' | 'blob';
}): Promise<Blob | void> => {
    try {
        // Convert markdown to HTML using our Markdown component
        const htmlContent = convertMarkdownToHTML(content);
        
        // Create complete HTML document with current app styles
        const fullHTML = createPDFDocument(htmlContent);
        
        // Configure html2pdf options for high quality
        const pdfOptions = {
            margin: [5, 5, 5, 5], // top, right, bottom, left in mm
            filename: options.filename,
            image: { type: 'jpeg', quality: 0.98 },
            html2canvas: { 
                scale: 2,
                useCORS: true,
                letterRendering: true,
                allowTaint: false,
                backgroundColor: '#ffffff'
            },
            jsPDF: { 
                unit: 'mm', 
                format: 'a4', 
                orientation: 'portrait',
                compress: true
            },
            pagebreak: { mode: ['avoid-all', 'css', 'legacy'] }
        };
        
        const pdf = html2pdf().set(pdfOptions).from(fullHTML);
        
        if (options.outputType === 'save') {
            await pdf.save();
        } else {
            return await pdf.outputPdf('blob');
        }
        
    } catch (error) {
        Log.error('Failed to generate PDF:', error);
        throw error;
    }
};

// Main function to generate PDF from markdown content and download it
export const generatePDFFromMarkdown = async (content: string, fileName: string): Promise<void> => {
    await generatePDF(content, {
        filename: fileName,
        outputType: 'save'
    });
};

// Function to generate PDF as blob for viewing (not used)
export const generatePDFBlob = async (content: string): Promise<Blob> => {
    const blob = await generatePDF(content, {
        outputType: 'blob'
    });
    
    if (!blob) {
        throw new Error('Failed to generate PDF blob');
    }
    
    return blob;
};
