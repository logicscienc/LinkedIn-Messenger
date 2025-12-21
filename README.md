# LinkedIn Messenger Automation (Golang – Proof of Concept)


## 🎥 Demo Video

Watch the full demo here:
https://www.loom.com/share/ab2df39e05644a4bb09a2dc9800dbe10

> **Educational & Evaluation Purpose Only**  
> This project is a technical proof-of-concept created solely for learning, experimentation, and candidate evaluation.  
> It **must not** be used in production or for real LinkedIn automation.

---

## 📌 Overview

This repository contains a **Golang-based LinkedIn Messenger automation proof-of-concept** built using the **Rod browser automation library**.

The primary goal of this project is to demonstrate:

- Ability to **learn a new language and ecosystem quickly**
- Advanced **browser automation patterns**
- **Human-like interaction simulation**
- Clean, modular **Go architecture**
- Safe and ethical automation design (demo-only mode)

This project intentionally avoids performing real LinkedIn actions and instead logs intended behavior for demonstration purposes.

---

## ⚠️ Important Disclaimer

- Automating LinkedIn violates LinkedIn’s Terms of Service.
- This project is **strictly for educational and technical evaluation**.
- No real connection requests or messages are sent.
- All actions are simulated and logged only.
- Do **NOT** use this tool on real accounts in production.

---

## 🧠 Key Concepts Demonstrated

- Cookie-based session persistence
- Graceful fallback to manual login
- Human-like typing simulation
- Randomized action delays
- Search pagination handling
- Duplicate profile detection
- Modular Go code organization
- Safe demo-mode execution

---

## 🗂️ Project Structure

```text
.
├── auth/         # Authentication & session handling
├── search/       # Profile search & pagination logic
├── connect/      # Mocked connection request logic
├── messaging/    # Mocked follow-up messaging logic
├── stealth/      # Human-like delays & typing simulation
├── config/       # Environment configuration loader
├── main.go       # Entry point and orchestration
├── .env.example  # Environment variable template
└── README.md
```

🔐 Authentication Flow
1. Attempts to restore session using saved cookies

2. Validates login state using page checks

3. Falls back to manual login if cookies are expired

4. Detects login success, invalid credentials, and checkpoints

5. Saves cookies after successful login for future reuse
All logic is implemented defensively to avoid crashes and infinite waits.

🔍 Search & Targeting
Builds LinkedIn search URLs dynamically using:

Job title

Company

Location

Keywords

Handles pagination across result pages

Extracts profile URLs safely

Removes duplicate profiles before processing

🤖 Safe Demo Mode (No Real Actions)
This project does not perform real LinkedIn actions.

Instead, it logs actions such as:

Connection request intent

Follow-up message intent
Example log output:
```
[CONNECT] Would send connection request to <profile-url>
[MSG] Would send follow-up message to <profile-url>
```
This ensures:

No spam

No Terms of Service violation

Safe evaluation environment

🧑‍💻 Human-like Behavior Simulation

The following stealth techniques are demonstrated:

Human-like typing with variable delays

Randomized wait times between actions

Natural pacing to mimic real user behavior

These are intentionally lightweight and safe for demo purposes.

⚙️ Environment Setup
1️. Clone Repository
```
git clone <your-repo-url>
cd <repo-folder>
```
2. Create .env File
   ```
   cp .env.example .env
3. Fill in your LinkedIn credentials:
   ```
   LINKEDIN_EMAIL=your_email@example.com
   LINKEDIN_PASSWORD=your_password
Never commit .env or cookies to GitHub.

Running the Project
```
go run .
```
🧪 Example Output
```
Login successful
Search results extracted
Processing profile 1/2
[CONNECT] Would send connection request
[MSG] Would send follow-up message
Demo run completed successfully
```

🧼 Security & Privacy

.env is ignored via .gitignore

Cookies are stored locally and never committed

No personal data is logged or transmitted

Demo mode prevents real platform interaction

🎯 Evaluation Focus

This project emphasizes:

Speed of learning new technologies

Problem-solving under ambiguity

Debugging complex automation flows

Clean and maintainable Go code

Ethical automation practices

📝 Notes

This project was built under a time-bound evaluation window.

The focus was on technical reasoning and execution, not production readiness.

AI-assisted tools were used responsibly to accelerate learning and debugging.

📜 License

This project is provided as-is for educational and evaluation purposes only.

🙏 Acknowledgements

Rod
 – Browser automation library

LinkedIn – UI reference (no affiliation)










