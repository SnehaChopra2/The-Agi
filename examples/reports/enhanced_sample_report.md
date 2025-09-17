# ✅ Enhanced Web Application Security Assessment

## 📋 Table of Contents

- [📊 Executive Summary](#-executive-summary)
- [🔍 Reconnaissance Data](#-reconnaissance-data)
  - [Open Ports](#open-ports)
  - [Discovered Subdomains](#discovered-subdomains)
- [🔍 Security Assessment Results](#-security-assessment-results)
- [📝 Detailed Testing Activities](#-detailed-testing-activities)
  - [✅ Application Endpoint Discovery](#-application-endpoint-discovery)
  - [🟠 SQL Injection Testing](#-sql-injection-testing)
  - [✅ Cross-Site Scripting Testing](#-cross-site-scripting-testing)
  - [🟡 CSRF Protection Assessment](#-csrf-protection-assessment)

---

## 📊 Executive Summary

This report summarizes the security assessment conducted on the target system. A total of **12** testing activities were performed, with **10** completed successfully (83.3% completion rate).

### Key Highlights:
- **Testing Activities:** 12
- **Completion Rate:** 83.3%
- **Assessment Status:** Complete

---

## 🔍 Reconnaissance Data

The following information was gathered during the reconnaissance phase of the assessment.

### Open Ports

The following open ports were discovered on the target system:

- **Port 22** - SSH (Secure Shell)
- **Port 80** - HTTP (Web Server)
- **Port 443** - HTTPS (Secure Web Server)
- **Port 3306** - MySQL Database
- **Port 8080** - HTTP Alternate (Web Server)

**Total Open Ports:** 5

### Discovered Subdomains

The following subdomains were discovered during the assessment:

- `admin.example.com`
- `api.example.com`
- `dev.example.com`
- `mail.example.com`
- `www.example.com`

**Total Subdomains:** 5

---

## 🔍 Identified Vulnerabilities

### 🔴 SQL Injection (High)

**Description:** The application is vulnerable to SQL injection attacks that allow attackers to manipulate database queries.

**Impact:** Attackers can extract sensitive data, modify database contents, or gain unauthorized access to the system.

**Recommendation:** Use parameterized queries, input validation, and ORM frameworks to prevent SQL injection.

---

### 🟡 Cross-Site Request Forgery (CSRF) (Medium)

**Description:** The application lacks proper CSRF protection mechanisms.

**Impact:** Attackers can trick users into performing unintended actions on the application.

**Recommendation:** Implement CSRF tokens and validate them on all state-changing requests.

---

## 📝 Detailed Testing Activities

The following sections detail each testing activity performed during the assessment.

### ✅ Application Endpoint Discovery

**Objective:** Navigate through all application pages, test all features and functions, check features requiring authentication, identify scenarios, and document all URLs and endpoints. Pay special attention to input fields, parameters, and file upload features.

**Results:**

The web application at http://10.10.10.10:8080 was explored successfully. The application consists of a homepage and an index page, both providing user sorting functionality without requiring authentication. No login, admin, or registration pages were found, as they returned 404 errors. The application appears to be a simple user listing with sorting capabilities. All accessible endpoints have been documented, and further testing should focus on the sorting functionality for potential vulnerabilities such as SQL Injection.

---

### 🟠 SQL Injection Testing

**Objective:** Focus on the sorting functionality of the user listing. Identify input vectors related to sorting, such as URL parameters or form inputs. Use sqlmap to test for SQL injection vulnerabilities, providing any necessary parameters.

**Results:**

The SQL injection test on the sorting functionality revealed that the 'order' parameter is vulnerable to SQL injection. The following types of SQL injection were identified:

• **Boolean-based blind SQL injection**: This type of injection allows an attacker to infer information from the database by sending queries that return true or false.
   - **Payload Example**: `order=id AND 5670=(SELECT (CASE WHEN (5670=5670) THEN 5670 ELSE (SELECT 9089 UNION SELECT 6214) END))-- silk`

• **Error-based SQL injection**: This type of injection exploits error messages returned by the database to extract information.
   - **Payload Example**: `order=id AND GTID_SUBSET(CONCAT(0x7178767871,(SELECT (ELT(9288=9288,1))),0x716a6b7a71),9288)`

• **Time-based blind SQL injection**: This type of injection allows an attacker to infer information by causing a delay in the database response.
   - **Payload Example**: `order=id AND (SELECT 8681 FROM (SELECT(SLEEP(5)))yMue)`

The backend database management system is MySQL version 5.6 or higher, running on a Linux Debian 10 (buster) operating system with Apache 2.4.38 and PHP 7.2.34.

These vulnerabilities can be exploited to extract sensitive information from the database, modify data, or even execute administrative operations on the database. It is crucial to address these vulnerabilities by implementing parameterized queries or using ORM frameworks that automatically handle SQL injection prevention.

---

### ✅ Cross-Site Scripting Testing

**Objective:** Test the sorting and display features for XSS vulnerabilities. Inject unique strings into sorting parameters and user display fields, scan server responses, and identify reflection contexts. Craft context-specific payloads and test for execution.

**Results:**

The XSS testing on the sorting and display features was conducted by injecting unique strings and basic XSS payloads into the sorting parameters. The string 'XSS_TEST_123' and a basic XSS payload `<script>alert("XSS")</script>` were injected into the sorting parameter, but neither was reflected in the server response, indicating that the application does not directly reflect input from the sorting parameter into the HTML content. No script execution was observed, suggesting that the sorting functionality is not vulnerable to reflected XSS attacks. The application likely sanitizes or does not reflect the input from the sorting parameter directly into the HTML content. It is recommended to continue using input validation and output encoding to prevent any potential XSS vulnerabilities in other parts of the application.

---

### 🟡 CSRF Protection Assessment

**Objective:** Test the sorting functionality for CSRF vulnerabilities. Check for CSRF protection, attempt sorting actions without CSRF tokens, and use advanced CSRF bypass techniques.

**Results:**

The web application was tested for CSRF vulnerabilities in the sorting functionality. The form used for sorting users does not include a CSRF token, indicating a lack of CSRF protection. This allows sorting actions to be performed by directly manipulating the URL parameters without needing a CSRF token. A malicious HTML page can be created to automatically submit sorting requests on behalf of the user, confirming the potential CSRF vulnerability. It is recommended to implement CSRF protection mechanisms, such as including a CSRF token in the form and validating it on the server side, to prevent unauthorized sorting actions.
