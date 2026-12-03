#!/usr/bin/env python3
"""
Catalog generator for ProMentor Specification Manual - Part 3 (Chapters 11 to 14).
Defines 35 features across Admin Operations, Financial Operations, System Settings, and Platform Telemetry.
"""

def get_chapters_11_to_14():
    chapters = []

    # ─── CHAPTER 11: Admin Operations, User Management & Moderation (10 features) ───
    ch11 = {
        "id": 11,
        "title": "Admin Operations, User Management & Moderation",
        "desc": "System operations dashboard, master user directory, mentor identity vetting, suspension and ban enforcement, content moderation, staff audit logging, corporate provisioning, and RBAC governance.",
        "features": [
            {
                "id": "ADM-01",
                "title": "Admin Control Center Overview & System Health KPI Dashboard",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/dashboard",
                "endpoints": "GET /api/v1/admin/kpis, GET /api/v1/admin/activity-stream",
                "business_logic": "Provides executive operations staff with real-time visibility into active video rooms, 24-hour GMV, platform take-rate revenue, pending mentor applications, and open disputes.",
                "architecture": "Aggregates key metrics using materialized views or Redis counters. Live WebSocket feed streams operational events (new user registered, session started, payment processed) to the admin console.",
                "prerequisites": "Staff account with 'admin' or 'super_admin' role credentials.",
                "browser_steps": [
                    ("Step 1", "Log in to Admin App", "Navigate to https://admin-stage.getpromentor.com/login and sign in with admin credentials."),
                    ("Step 2", "Inspect KPI Cards", "Review top metric cards: 'Gross Merchandise Value ($48,250)', 'Active Calls (14)', 'Pending Vetting (6)', 'Open Disputes (1)'."),
                    ("Step 3", "Review Activity Stream", "Observe real-time ticker on right showing live system events with relative timestamps."),
                    ("Step 4", "Inspect Server Status Pill", "Verify green pulse pill in navbar: 'All Systems Operational'.")
                ],
                "expected_ui": "Executive dark-mode/slate dashboard with statistical sparklines, high-contrast KPI cards, and auto-refreshing activity stream.",
                "expected_network": "GET /api/v1/admin/kpis returns HTTP 200 with JSON summary metrics. WebSocket connects to /admin/ws/live-feed.",
                "expected_db": "Read-only analytical query querying 'users', 'sessions', 'escrow_holds', and 'disputes'.",
                "edge_cases": "If Redis connection drops, dashboard displays amber degraded mode badge and falls back to polling database every 30s."
            },
            {
                "id": "ADM-02",
                "title": "Master User Directory with Role Modification & Impersonation",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/users",
                "endpoints": "GET /api/v1/admin/users, PATCH /api/v1/admin/users/:id/role, POST /api/v1/admin/impersonate",
                "business_logic": "Enables administrators to search across all registered users, filter by account status/role, modify permission tiers, and securely impersonate users for customer support troubleshooting.",
                "architecture": "Staff actions require explicit admin permissions. Impersonation issues a temporary scoped JWT containing claims `impersonated_by_admin: uuid` and expires in 30 minutes. All actions logged to 'admin_audit_logs'.",
                "prerequisites": "Super Admin session active.",
                "browser_steps": [
                    ("Step 1", "Navigate to Users Directory", "Click 'Users' in admin sidebar."),
                    ("Step 2", "Search User", "Type 'alex@example.com' into master search input."),
                    ("Step 3", "Open User Details Drawer", "Click on Alex Morgan's table row to slide out user management drawer."),
                    ("Step 4", "Change Role", "Change role dropdown from 'mentee' to 'mentor'."),
                    ("Step 5", "Trigger Support Impersonation", "Click 'Impersonate User (Support Mode)' button."),
                    ("Step 6", "Verify Support Banner", "Observe redirect into mentee web app with prominent top yellow warning banner: 'Viewing as Alex Morgan - Click here to return to Admin'.")
                ],
                "expected_ui": "Filterable data grid with pagination (25/50/100). Slide-over inspector panel. Prominent yellow sticky banner during impersonation mode.",
                "expected_network": "POST /api/v1/admin/impersonate with {'user_id': '...'} returns HTTP 200 with impersonation JWT token.",
                "expected_db": "Table 'admin_audit_logs': action='impersonate_user', target_user_id='...', staff_id='...'.",
                "edge_cases": "Impersonating another Super Admin is strictly forbidden by policy and rejected with HTTP 403 Forbidden."
            },
            {
                "id": "ADM-03",
                "title": "Mentor Application Verification, Credential & ID Vetting",
                "role": "Compliance Officer / Admin",
                "url": "https://admin-stage.getpromentor.com/admin/mentors/vetting",
                "endpoints": "GET /api/v1/admin/mentors/pending, POST /api/v1/admin/mentors/:id/approve, POST /api/v1/admin/mentors/:id/reject",
                "business_logic": "Vets aspiring mentors to protect platform quality, inspecting LinkedIn profiles, government photo IDs, professional resumes, and proposed coaching categories before granting public listing privileges.",
                "architecture": "Mentor applications stored in 'mentor_applications' table with status='submitted'. Approval sets mentor's profile status='approved', sets is_published=true, and fires MentorApprovedTransactionalEmail.",
                "prerequisites": "At least one pending mentor application in review queue.",
                "browser_steps": [
                    ("Step 1", "Open Vetting Queue", "Navigate to Admin -> Mentors -> Vetting Queue."),
                    ("Step 2", "Select Application", "Click pending application for 'Dr. Elena Rostova'."),
                    ("Step 3", "Review Submitted Credentials", "Inspect resume PDF preview, LinkedIn link, and ID document."),
                    ("Step 4", "Review Bio & Pricing", "Review proposed $150/hr rate and specialties in Go/Kubernetes."),
                    ("Step 5", "Click Approve", "Click green 'Approve & Publish Mentor' button."),
                    ("Step 6", "Verify Public Activation", "Observe application disappears from pending queue and mentor profile becomes searchable on public site.")
                ],
                "expected_ui": "Split-screen review layout: Applicant details on left, document PDF/image preview on right. Quick 'Approve' and 'Reject with Note' buttons.",
                "expected_network": "POST /api/v1/admin/mentors/:id/approve returns HTTP 200 with {'status': 'approved'}.",
                "expected_db": "Table 'mentor_applications': status='approved', reviewed_by=staff_id, reviewed_at=NOW(). Table 'user_profiles': is_published=true.",
                "edge_cases": "Rejecting requires entering a constructive reason which is emailed to the applicant with an invitation to re-apply."
            },
            {
                "id": "ADM-04",
                "title": "Account Suspension, Ban Enforcement & Security Lockdown",
                "role": "Trust & Safety Admin",
                "url": "https://admin-stage.getpromentor.com/admin/users",
                "endpoints": "POST /api/v1/admin/users/:id/suspend, POST /api/v1/admin/users/:id/ban",
                "business_logic": "Allows administrators to immediately freeze accounts engaged in fraud, harassment, or Terms of Service violations, revoking active sessions and preventing re-registration.",
                "architecture": "Sets user status to 'suspended' or 'banned'. Immediately revokes all active refresh tokens in 'user_sessions'. Blacklists email hash and IP address. Middleware rejects all subsequent requests from banned user.",
                "prerequisites": "Active user account identified for disciplinary action.",
                "browser_steps": [
                    ("Step 1", "Open User Profile in Admin", "Search for target user in admin user directory."),
                    ("Step 2", "Click Suspend Account", "Click 'Actions' -> 'Suspend Account'."),
                    ("Step 3", "Select Duration & Reason", "Choose '7 Days Suspension' and select reason 'Violation of Harassment Policy'."),
                    ("Step 4", "Confirm Suspension", "Type 'SUSPEND' in confirmation dialog and submit."),
                    ("Step 5", "Verify Banned State", "Open an incognito window and attempt to log in with suspended user credentials. Observe error: 'Account suspended for policy violation'." )
                ],
                "expected_ui": "Destructive red action buttons with double-confirmation dialog. Status badge on user table turns red: 'Suspended (Until Dec 5)'.",
                "expected_network": "POST /api/v1/admin/users/:id/suspend with {'duration_days': 7, 'reason': '...'} returns HTTP 200.",
                "expected_db": "Table 'users': status='suspended', suspension_expires_at = NOW() + 7 days. Table 'user_sessions': all rows marked revoked=true.",
                "edge_cases": "Any scheduled sessions during the suspension period are automatically cancelled and 100% refunded to the counterpart."
            },
            {
                "id": "ADM-05",
                "title": "User Content & Profile Moderation Queue",
                "role": "Trust & Safety Admin",
                "url": "https://admin-stage.getpromentor.com/admin/moderation",
                "endpoints": "GET /api/v1/admin/moderation/queue, POST /api/v1/admin/moderation/:id/resolve",
                "business_logic": "Centralizes all user-generated flags (reported chat messages, inappropriate reviews, flagged avatars, spam bios) into an actionable staff triage queue.",
                "architecture": "Triage items pulled from 'moderation_reports' table sorted by priority (harassment > spam). Resolving an item executes appropriate action (delete content, warn user, or dismiss report).",
                "prerequisites": "At least 1 flagged message or review pending moderation.",
                "browser_steps": [
                    ("Step 1", "Open Moderation Queue", "Go to https://admin-stage.getpromentor.com/admin/moderation."),
                    ("Step 2", "Review Flagged Content", "Click flagged chat message item reported for harassment."),
                    ("Step 3", "Inspect Message Context", "Review the reported message highlighted in red along with 3 prior and 3 subsequent context messages."),
                    ("Step 4", "Choose Enforcement Action", "Click 'Delete Message & Issue Formal Warning'."),
                    ("Step 5", "Submit Resolution", "Click 'Resolve Report'. Observe item clears from queue.")
                ],
                "expected_ui": "Kanban or list view of flagged incidents with severity badges (High, Medium, Low). Context inspection panel.",
                "expected_network": "POST /api/v1/admin/moderation/:id/resolve with {'action': 'delete_and_warn'} returns HTTP 200.",
                "expected_db": "Table 'moderation_reports': status='resolved', resolved_by=staff_id. Table 'chat_messages': is_deleted=true. Table 'user_warnings': row inserted.",
                "edge_cases": "False reports can be dismissed with reason 'Report Dismissed - Content Compliant', leaving user content intact."
            },
            {
                "id": "ADM-06",
                "title": "System Audit Trail, Staff Action Logging & IP Forensics",
                "role": "Security Officer / Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/audit-logs",
                "endpoints": "GET /api/v1/admin/audit-logs?search=...&limit=50",
                "business_logic": "Maintains an immutable, legally defensible audit log recording every administrative action (role changes, manual refunds, suspensions, configuration tweaks) with staff ID and IP addresses.",
                "architecture": "Audit entries written synchronously to 'staff_audit_logs' table. Includes staff_user_id, IP address, user_agent, action, target_entity, and before/after JSON diffs. Table is append-only with strict DELETE/UPDATE database triggers disabled.",
                "prerequisites": "Staff account browsing audit records.",
                "browser_steps": [
                    ("Step 1", "Open Audit Logs", "Navigate to Admin -> Security -> Audit Logs."),
                    ("Step 2", "Filter by Action", "Select filter 'role_change' from action dropdown."),
                    ("Step 3", "Inspect Log Row", "Click on recent log entry: 'Staff John Doe promoted user Jane to Admin'."),
                    ("Step 4", "Review JSON Diff", "Modal displays visual side-by-side JSON diff: `role: 'mentee'` -> `role: 'admin'`."),
                    ("Step 5", "Verify Forensics", "Verify IP address '192.168.1.100' and geolocation details display.")
                ],
                "expected_ui": "High-density tabular log viewer with timestamp, operator, action tag, IP badge, and expandable diff inspector.",
                "expected_network": "GET /api/v1/admin/audit-logs returns HTTP 200 with structured audit records and metadata.",
                "expected_db": "PostgreSQL query: SELECT * FROM staff_audit_logs ORDER BY created_at DESC LIMIT 50.",
                "edge_cases": "Audit log tables cannot be edited or purged by any application role; attempts to run DELETE return PostgreSQL permission denied."
            },
            {
                "id": "ADM-07",
                "title": "Organization & Corporate Mentorship Account Provisioning",
                "role": "Enterprise Admin",
                "url": "https://admin-stage.getpromentor.com/admin/organizations",
                "endpoints": "POST /api/v1/admin/organizations, GET /api/v1/admin/organizations/:id",
                "business_logic": "Enables B2B corporate sales by creating dedicated organization tenancies (e.g. 'Google Engineering L&D', 'Stripe Career Coaching') with prepaid seat quotas and domain-restricted SSO.",
                "architecture": "Organizations stored in 'organizations' table with allocated seats and credit allowances. Users linked via 'organization_members' table with SAML/OIDC SSO domain routing.",
                "prerequisites": "Super Admin access.",
                "browser_steps": [
                    ("Step 1", "Open Organizations", "Go to Admin -> Enterprise -> Organizations."),
                    ("Step 2", "Click Create Organization", "Click '+ New Enterprise Tenant'."),
                    ("Step 3", "Enter Company Info", "Type Name 'Acme Corp', Slug 'acme-corp', Allowed Domains 'acme.com'."),
                    ("Step 4", "Allocate Credit Budget", "Enter Prepaid Mentorship Budget: '$25,000.00' and Seat Limit: '100'."),
                    ("Step 5", "Save Organization", "Click 'Provision Tenant'."),
                    ("Step 6", "Verify Tenant Dashboard", "Verify Acme Corp appears in active enterprise list with generated invitation links.")
                ],
                "expected_ui": "Enterprise management console with seat utilization meters, domain matching rules, and billing contact details.",
                "expected_network": "POST /api/v1/admin/organizations returns HTTP 201 Created with organization details.",
                "expected_db": "Table 'organizations': row created with name, slug, domains_array, credit_balance_cents=2500000.",
                "edge_cases": "Users registering with an email matching '@acme.com' are automatically routed to the corporate onboarding flow."
            },
            {
                "id": "ADM-08",
                "title": "Batch User Management, CSV Export & Bulk Operations",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/users",
                "endpoints": "POST /api/v1/admin/users/batch, GET /api/v1/admin/users/export",
                "business_logic": "Allows administrators to perform batch actions across hundreds of accounts simultaneously, such as exporting users to CSV for marketing analysis or bulk sending system notices.",
                "architecture": "Streamed CSV generation for memory-efficient exports across 100k+ users. Batch updates execute inside a single transactional batch with rate-limited worker processing.",
                "prerequisites": "Admin user directory with active search query.",
                "browser_steps": [
                    ("Step 1", "Select Users in Directory", "Check master checkbox in user directory table header to select all 50 visible users."),
                    ("Step 2", "Open Batch Actions Menu", "Click 'Bulk Actions (50 Selected)' dropdown."),
                    ("Step 3", "Choose Action", "Select 'Export Selected to CSV'."),
                    ("Step 4", "Confirm Export", "Click 'Download CSV' in confirmation dialog."),
                    ("Step 5", "Verify File", "Open downloaded 'promentor_users_export.csv' and verify column headers: user_id, email, name, role, created_at, status.")
                ],
                "expected_ui": "Floating selection action bar appears when rows are checked. Progress dialog for large exports.",
                "expected_network": "GET /api/v1/admin/users/export?filter=... returns HTTP 200 with text/csv stream.",
                "expected_db": "PostgreSQL cursor stream: SELECT user_id, email, full_name, role, status FROM users.",
                "edge_cases": "Bulk operations exceeding 1,000 users are automatically queued as background jobs with an in-app completion alert."
            },
            {
                "id": "ADM-09",
                "title": "Admin Role-Based Access Control (RBAC) & Permission Groups",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/settings/roles",
                "endpoints": "GET /api/v1/admin/roles, PUT /api/v1/admin/roles/:id/permissions",
                "business_logic": "Enforces strict principle of least privilege among staff, allowing creation of fine-grained administrative roles (e.g. 'Support Agent', 'Finance Officer', 'Vetting Reviewer') with scoped permissions.",
                "architecture": "Permissions defined as strings: `users:read`, `users:write`, `financial:refund`, `system:config`. Roles and assignments stored in 'staff_roles' and 'staff_role_permissions' tables. Backend Authorize(perm) middleware checks JWT claims.",
                "prerequisites": "Super Admin logged into role management panel.",
                "browser_steps": [
                    ("Step 1", "Open Roles & Permissions", "Go to Admin Settings -> Roles & Access Control."),
                    ("Step 2", "Select Role", "Click 'Support Specialist' role."),
                    ("Step 3", "Inspect Permissions Matrix", "Observe checkboxes for User Management, Financials, Content Moderation, and System Settings."),
                    ("Step 4", "Revoke Financial Refund", "Uncheck 'financial:issue_refund' permission."),
                    ("Step 5", "Save Role Changes", "Click 'Save Permissions'."),
                    ("Step 6", "Verify Restricted Access", "Log in as a Support Specialist and verify 'Issue Refund' button is disabled/hidden.")
                ],
                "expected_ui": "Categorized permission checklist with warning callouts next to dangerous privileges. Status pills showing number of staff members assigned.",
                "expected_network": "PUT /api/v1/admin/roles/:id/permissions with {'permissions': [...]} returns HTTP 200.",
                "expected_db": "Table 'staff_role_permissions': records updated to reflect revised permission set.",
                "edge_cases": "The 'Super Admin' role has immutable permissions that cannot be accidentally modified or locked out."
            },
            {
                "id": "ADM-10",
                "title": "Two-Person Rule Authorization for Critical Operations",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/approvals",
                "endpoints": "POST /api/v1/admin/actions/propose, POST /api/v1/admin/actions/:id/approve",
                "business_logic": "Mitigates insider threats and catastrophic human errors by requiring two distinct administrators to sign off on high-risk operations (e.g. bulk database refunds > $10,000, permanent tenant deletion).",
                "architecture": "High-risk actions create an entry in 'pending_dual_approvals' with status='pending_peer_signature'. The proposing administrator cannot approve their own action. Action executes only upon second valid signature.",
                "prerequisites": "Two distinct Super Admin accounts available.",
                "browser_steps": [
                    ("Step 1", "Initiate High-Risk Action in Admin A", "In Admin A session, trigger 'Global System Maintenance Mode'."),
                    ("Step 2", "Observe Dual-Approval Prompt", "Modal displays: 'This action requires two-person authorization. Proposed by you. Awaiting second admin approval'."),
                    ("Step 3", "Submit Proposal", "Click 'Submit for Peer Authorization'."),
                    ("Step 4", "Log In as Admin B", "Open Admin B session and navigate to /admin/approvals."),
                    ("Step 5", "Review & Authorize", "Review proposal details and click 'Sign & Execute Action'."),
                    ("Step 6", "Verify Execution", "Observe action executes successfully with both digital signatures recorded.")
                ],
                "expected_ui": "Pending approval banner. Action card showing proposer avatar, execution payload, expiration countdown (24h), and approve/reject buttons.",
                "expected_network": "POST /api/v1/admin/actions/:id/approve returns HTTP 200 with {'executed': true}.",
                "expected_db": "Table 'pending_dual_approvals': status='approved', approved_by=admin_b_id, executed_at=NOW().",
                "edge_cases": "If a second admin rejects the proposal, status transitions to 'rejected' and no changes are made to platform state."
            }
        ]
    }
    chapters.append(ch11)

    # ─── CHAPTER 12: Admin Financial Reconciliation, Disputes & Escrow Release (9 features) ───
    ch12 = {
        "id": 12,
        "title": "Admin Financial Reconciliation, Disputes & Escrow Release",
        "desc": "Unified financial dashboard, GMV monitoring, manual escrow releases, dispute adjudication, refund processing engine, dynamic platform commission tiers, and 1099 tax exports.",
        "features": [
            {
                "id": "FIN-01",
                "title": "Unified Financial Dashboard & Platform Gross Merchandise Value (GMV)",
                "role": "Finance Admin",
                "url": "https://admin-stage.getpromentor.com/admin/finance",
                "endpoints": "GET /api/v1/admin/finance/summary, GET /api/v1/admin/finance/ledger-balance",
                "business_logic": "Gives finance teams real-time oversight of all platform monetary movements: total gross bookings, net platform revenue, active escrow liabilities, and pending payout queues.",
                "architecture": "Calculates platform metrics directly from double-entry ledger accounts. Reconciles Stripe platform balance with internal ledger liability balances every hour.",
                "prerequisites": "Finance Admin login credentials.",
                "browser_steps": [
                    ("Step 1", "Open Finance Dashboard", "Navigate to https://admin-stage.getpromentor.com/admin/finance."),
                    ("Step 2", "Review Balances", "Inspect 'Total GMV ($142,500)', 'Platform Net Revenue ($21,375)', 'Escrow Liability ($18,200)', 'Available Payout Balance ($45,600)'."),
                    ("Step 3", "Check Reconciliation Status", "Verify green badge: 'Ledger Reconciled with Stripe (Variance: $0.00)'."),
                    ("Step 4", "Export Financial Summary", "Click 'Export Monthly P&L (Excel)' button.")
                ],
                "expected_ui": "Clean financial accounting cards with currency formatting, reconciliation audit status pill, and ledger charts.",
                "expected_network": "GET /api/v1/admin/finance/summary returns HTTP 200 with complete ledger breakdown.",
                "expected_db": "SELECT sum(amount_cents) FROM ledger_entries WHERE account_id = 'escrow_liability'.",
                "edge_cases": "Any variance between Stripe actual balance and internal ledger automatically displays red alert banner."
            },
            {
                "id": "FIN-02",
                "title": "Escrow Hold Monitoring, Manual Release & Frozen Funds",
                "role": "Finance Admin",
                "url": "https://admin-stage.getpromentor.com/admin/finance/escrow",
                "endpoints": "GET /api/v1/admin/escrow/holds, POST /api/v1/admin/escrow/:id/release, POST /api/v1/admin/escrow/:id/freeze",
                "business_logic": "Enables administrators to inspect all session funds currently held in escrow, manually release funds early to a mentor, or freeze funds pending investigation.",
                "architecture": "Interacts with 'escrow_holds' table. Releasing triggers double-entry ledger settlement moving funds from Escrow Liability account to Mentor Payable account.",
                "prerequisites": "Session held in escrow with pending release.",
                "browser_steps": [
                    ("Step 1", "Open Escrow Manager", "Go to Admin -> Finance -> Escrow Holds."),
                    ("Step 2", "Locate Session Escrow", "Find escrow hold for Session #SES-8821 ($150.00)."),
                    ("Step 3", "Inspect Hold Details", "Review hold timestamp, scheduled release date, and participant names."),
                    ("Step 4", "Trigger Early Release", "Click 'Manual Release' button."),
                    ("Step 5", "Confirm Action", "Confirm dialog: 'Release $127.50 to mentor balance immediately?' -> Click 'Confirm Release'."),
                    ("Step 6", "Verify Status", "Observe escrow status updates to 'Settled Early by Admin'.")
                ],
                "expected_ui": "Table of active escrow holds with release timers. Action buttons for 'Release Now' and 'Freeze Funds'.",
                "expected_network": "POST /api/v1/admin/escrow/:id/release with {'reason': 'manual_admin_approval'} returns HTTP 200.",
                "expected_db": "Table 'escrow_holds': status='settled', settled_at=NOW(). Table 'ledger_entries': entries recorded.",
                "edge_cases": "Frozen funds are locked indefinitely until explicitly unfrozen by an administrator with recorded justification."
            },
            {
                "id": "FIN-03",
                "title": "Session Dispute Adjudication & Evidence Review",
                "role": "Dispute Specialist / Admin",
                "url": "https://admin-stage.getpromentor.com/admin/disputes",
                "endpoints": "GET /api/v1/admin/disputes/:id, POST /api/v1/admin/disputes/:id/adjudicate",
                "business_logic": "Resolves formal conflicts between mentees and mentors (e.g. mentor failed to show up, audio issues prevented session, mentee claims inadequate advice) based on evidence.",
                "architecture": "Aggregates WebRTC connection telemetry (duration in room, audio packets sent), chat history, and submitted screenshots into a unified dispute dossier. Adjudication updates session and ledger.",
                "prerequisites": "Active dispute submitted by mentee for recent session.",
                "browser_steps": [
                    ("Step 1", "Open Dispute Portal", "Go to Admin -> Disputes and select Dispute #DSP-402."),
                    ("Step 2", "Review Mentee Claim", "Read claim: 'Mentor was 35 minutes late and call ended after 15 minutes'."),
                    ("Step 3", "Inspect WebRTC Telemetry", "Inspect automated call logs: Mentor entered at 1:35 PM, exited at 1:52 PM (Total 17 minutes)."),
                    ("Step 4", "Review Chat Transcript", "Review in-call chat logs during session."),
                    ("Step 5", "Render Ruling", "Select ruling: 'Uphold Mentee Claim (Full Refund)'."),
                    ("Step 6", "Execute Adjudication", "Click 'Resolve Dispute & Execute Refund'.")
                ],
                "expected_ui": "Side-by-side dispute dossier: Mentee claim, Mentor defense, Automated WebRTC Telemetry Log, Resolution Selector.",
                "expected_network": "POST /api/v1/admin/disputes/:id/adjudicate with {'ruling': 'refund_mentee', 'notes': '...'} returns HTTP 200.",
                "expected_db": "Table 'disputes': status='resolved', resolution='full_refund'. Table 'escrow_holds': status='refunded'.",
                "edge_cases": "Administrators can also issue split rulings (e.g. 50% refund to mentee, 50% partial payout to mentor for partial time)."
            },
            {
                "id": "FIN-04",
                "title": "Full & Partial Refund Processing Engine",
                "role": "Finance Admin",
                "url": "https://admin-stage.getpromentor.com/admin/finance/refunds",
                "endpoints": "POST /api/v1/admin/refunds/issue",
                "business_logic": "Issues full or partial monetary refunds back to the mentee's original payment method via Stripe, reversing platform fees and adjusting ledger liabilities accordingly.",
                "architecture": "Calls Stripe Refunds API (`stripe.Refund.create`). Generates reversing ledger transaction: Debit Escrow Liability / Platform Revenue, Credit Mentee Cash. Creates invoice credit note.",
                "prerequisites": "Paid session eligible for refund.",
                "browser_steps": [
                    ("Step 1", "Open Refund Wizard", "Navigate to Admin -> Finance -> Issue Refund."),
                    ("Step 2", "Search Booking", "Enter Booking Reference #BK-9041."),
                    ("Step 3", "Select Refund Type", "Choose 'Partial Refund'."),
                    ("Step 4", "Enter Refund Amount", "Type amount '$50.00' (out of $150.00 total)."),
                    ("Step 5", "Input Refund Reason", "Select reason 'Customer Satisfaction Adjustment' and enter note."),
                    ("Step 6", "Execute Refund", "Click 'Process Stripe Refund' and verify green confirmation.")
                ],
                "expected_ui": "Refund calculation modal showing original payment, requested refund, remaining balance, and net fee adjustment.",
                "expected_network": "POST /api/v1/admin/refunds/issue with {'payment_id': '...', 'amount_cents': 5000} returns HTTP 200 with Stripe refund ID.",
                "expected_db": "Table 'refunds': row created with stripe_refund_id, amount_cents=5000, status='succeeded'. Ledger updated.",
                "edge_cases": "Cannot refund more than the original transaction amount minus any previously issued partial refunds."
            },
            {
                "id": "FIN-05",
                "title": "Platform Fee Configuration & Dynamic Commission Tiers",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/finance/fees",
                "endpoints": "GET /api/v1/admin/finance/fees, PUT /api/v1/admin/finance/fees",
                "business_logic": "Configures standard platform take-rate percentages and defines progressive volume tiers (e.g. 15% standard, 10% for mentors earning > $5,000/month, 8% for > $10,000/month).",
                "architecture": "Stored in 'commission_tiers' table. Commission engine dynamically looks up mentor's 30-day trailing revenue when settling escrow to determine applicable fee rate.",
                "prerequisites": "Super Admin login.",
                "browser_steps": [
                    ("Step 1", "Open Fee Configuration", "Go to Admin -> Finance -> Platform Fees."),
                    ("Step 2", "Review Base Take-Rate", "Observe current default commission rate: '15.0%'."),
                    ("Step 3", "Add Volume Tier", "Click '+ Add Volume Incentive Tier'."),
                    ("Step 4", "Configure Tier", "Set Tier Name 'VIP Mentor', Minimum 30-day Volume '$5,000.00', Commission Rate '10.0%'."),
                    ("Step 5", "Save Changes", "Click 'Save Fee Configuration'."),
                    ("Step 6", "Verify Immediate Effect", "Verify fee rules list updates with effective date timestamp.")
                ],
                "expected_ui": "Table of active commission tiers with drag-and-drop hierarchy. Impact simulator calculating projected platform margins.",
                "expected_network": "PUT /api/v1/admin/finance/fees with updated tiers JSON returns HTTP 200.",
                "expected_db": "Table 'commission_tiers': row inserted with min_volume_cents=500000, fee_pct=10.0.",
                "edge_cases": "Modifying fee tiers applies only to future session bookings; existing confirmed sessions retain locked-in rates."
            },
            {
                "id": "FIN-06",
                "title": "Chargeback Defense Management & Stripe Dispute Handling",
                "role": "Dispute Specialist / Finance Admin",
                "url": "https://admin-stage.getpromentor.com/admin/finance/chargebacks",
                "endpoints": "GET /api/v1/admin/chargebacks, POST /api/v1/admin/chargebacks/:id/evidence",
                "business_logic": "Defends against fraudulent bank credit card chargebacks by assembling compelling evidence (session logs, IP timestamps, signed agreements) and submitting directly to Stripe/banks.",
                "architecture": "Stripe webhook charge.dispute.created ingests dispute. System auto-compiles Evidence Dossier (customer IP, email verification date, WebRTC session duration, chat logs). Admin reviews and submits via Stripe API.",
                "prerequisites": "Received chargeback alert from Stripe test webhook.",
                "browser_steps": [
                    ("Step 1", "Open Chargebacks Portal", "Go to Admin -> Finance -> Chargebacks."),
                    ("Step 2", "Select Chargeback", "Click on chargeback #CHG-218 (Dispute Reason: 'Product Unrecognized')."),
                    ("Step 3", "Review Auto-Compiled Dossier", "Inspect pre-populated evidence: Customer Name, Verified IP, Login History, Session Attendance Log."),
                    ("Step 4", "Attach Service Agreement", "Upload signed ProMentor Terms of Service PDF."),
                    ("Step 5", "Submit to Stripe", "Click 'Submit Dispute Evidence to Card Issuer'.")
                ],
                "expected_ui": "Evidence submission wizard with countdown deadline timer (e.g. 'Evidence due in 4 days'). Progress checklist.",
                "expected_network": "POST /api/v1/admin/chargebacks/:id/evidence returns HTTP 200 with Stripe dispute status 'under_review'.",
                "expected_db": "Table 'chargebacks': evidence_submitted=true, submitted_at=NOW(). Table 'audit_logs': records staff submission.",
                "edge_cases": "When a chargeback is won, the disputed funds and fee are credited back to the platform ledger automatically."
            },
            {
                "id": "FIN-07",
                "title": "Double-Entry Ledger Reconciliation & Discrepancy Auditing",
                "role": "Finance Auditor",
                "url": "https://admin-stage.getpromentor.com/admin/finance/reconciliation",
                "endpoints": "POST /api/v1/admin/finance/reconcile, GET /api/v1/admin/finance/reconciliation-report",
                "business_logic": "Runs automated nightly balance audits verifying that the mathematical sum of all ledger debits minus credits equals zero, flagging any anomaly for human audit.",
                "architecture": "Runs SQL integrity invariant: `SELECT sum(amount_cents) FROM ledger_entries;` (must strictly equal 0). Compares external Stripe balance with platform internal cash clearing accounts.",
                "prerequisites": "Finance auditor access.",
                "browser_steps": [
                    ("Step 1", "Open Reconciliation Tool", "Navigate to Admin -> Finance -> Reconciliation."),
                    ("Step 2", "Click Run Audit", "Click 'Run Full Ledger Integrity Audit' button."),
                    ("Step 3", "Inspect Progress Indicator", "Wait 3 seconds as system audits 14,000 ledger entries across 8 accounts."),
                    ("Step 4", "Review Report", "Observe green report card: 'Ledger Balanced: Total Debits = Total Credits ($245,120.00). Discrepancy: $0.00'."),
                    ("Step 5", "Download Audit Certificate", "Click 'Download Signed Audit Report (PDF)'.")
                ],
                "expected_ui": "Balance sheet layout showing Assets = Liabilities + Equity. Status pill displaying 'Zero Discrepancy'.",
                "expected_network": "POST /api/v1/admin/finance/reconcile returns HTTP 200 with {'balanced': true, 'total_volume_cents': 24512000, 'discrepancy': 0}.",
                "expected_db": "Table 'reconciliation_audits': row created with balanced=true, entries_audited=14000, auditor_id=staff_id.",
                "edge_cases": "If any simulated imbalance is injected, system blocks automated payouts immediately and pages security staff."
            },
            {
                "id": "FIN-08",
                "title": "Payout Batch Run Inspection & Manual Hold Overrides",
                "role": "Finance Admin",
                "url": "https://admin-stage.getpromentor.com/admin/finance/payout-batches",
                "endpoints": "GET /api/v1/admin/payouts/batches, POST /api/v1/admin/payouts/batches/:id/execute",
                "business_logic": "Allows finance controllers to inspect scheduled weekly payout batches before execution, review total disbursement amounts, and place manual holds on specific mentor transfers.",
                "architecture": "Batch processor aggregates pending transfers into a draft batch record. Controllers can toggle individual items between 'approved' and 'held'. Executing the batch triggers bulk Stripe Transfers.",
                "prerequisites": "Draft payout batch prepared by cron for weekly disbursement.",
                "browser_steps": [
                    ("Step 1", "Open Payout Batches", "Navigate to Admin -> Finance -> Payout Batches."),
                    ("Step 2", "Select Draft Batch", "Click 'Batch #BAT-2026-48 (Draft)' totaling $34,800.00 across 85 mentors."),
                    ("Step 3", "Inspect Itemized List", "Sort by transfer amount to inspect largest disbursements."),
                    ("Step 4", "Place Manual Hold", "On mentor with recent dispute, click 'Place on Hold' toggle."),
                    ("Step 5", "Authorize Batch", "Click green 'Authorize & Dispatch Payout Batch' button."),
                    ("Step 6", "Verify Transfer Initiation", "Observe batch transitions to 'Processing' with live transfer progress meter.")
                ],
                "expected_ui": "Batch summary drawer with total count, total amount, hold count, and 'Authorize Batch' dual-control button.",
                "expected_network": "POST /api/v1/admin/payouts/batches/:id/execute returns HTTP 200 with {'status': 'processing', 'transfers_queued': 84}.",
                "expected_db": "Table 'payout_batches': status='executing', authorized_by=staff_id, authorized_at=NOW().",
                "edge_cases": "Transfers placed on hold remain in the mentor's payable balance and are excluded from the banking transfer file."
            },
            {
                "id": "FIN-09",
                "title": "Financial Year-End Tax Reporting & 1099 Export",
                "role": "Finance Officer",
                "url": "https://admin-stage.getpromentor.com/admin/finance/tax-reports",
                "endpoints": "GET /api/v1/admin/finance/tax/1099-summary, POST /api/v1/admin/finance/tax/generate-irs-file",
                "business_logic": "Generates year-end tax compliance summaries for all mentors earning over $600/year and compiles IRS-compliant electronic 1099-NEC transmission files.",
                "architecture": "Aggregates total gross payments settled to mentors within the tax calendar year. Generates IRS Publication 1220 formatted electronic filing file or integrates with Tax1099 API.",
                "prerequisites": "End of tax year with completed session payouts.",
                "browser_steps": [
                    ("Step 1", "Open Tax Reporting", "Go to Admin -> Finance -> Tax Compliance."),
                    ("Step 2", "Select Tax Year", "Select year '2025' from dropdown."),
                    ("Step 3", "Inspect 1099 Eligible Mentors", "Review list of 142 mentors who earned >= $600.00."),
                    ("Step 4", "Validate TIN Status", "Verify 100% of eligible mentors have certified W-9 forms on file."),
                    ("Step 5", "Generate IRS File", "Click 'Generate IRS Pub 1220 Electronic File'."),
                    ("Step 6", "Download Export", "Observe encrypted transmission file downloads with SHA-256 checksum.")
                ],
                "expected_ui": "Tax compliance dashboard with threshold trackers, TIN validation percentages, and IRS export actions.",
                "expected_network": "GET /api/v1/admin/finance/tax/1099-summary?year=2025 returns HTTP 200 with eligible mentor list.",
                "expected_db": "Table 'tax_filings': tax_year=2025, total_eligible_mentors=142, total_earnings_cents=51200000.",
                "edge_cases": "Mentors with missing W-9 forms are flagged in a prominent red remediation table with automated email reminder triggers."
            }
        ]
    }
    chapters.append(ch12)

    # ─── CHAPTER 13: Admin System Settings, Audit Logging & Compliance (8 features) ───
    ch13 = {
        "id": 13,
        "title": "Admin System Settings, Audit Logging & Compliance",
        "desc": "Global platform feature flags, canary rollouts, maintenance mode triggers, email template editors, legal consent versioning, rate limiting configuration, and automated GDPR data pruning.",
        "features": [
            {
                "id": "SYS-01",
                "title": "Global Platform Feature Flags & Canary Deployment Control",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/settings/flags",
                "endpoints": "GET /api/v1/admin/flags, PUT /api/v1/admin/flags/:key",
                "business_logic": "Enables instant runtime toggling of new platform capabilities (e.g. 'webauthn_passkeys', 'ai_semantic_search') and gradual percentage rollouts without code deployments.",
                "architecture": "Feature flags stored in PostgreSQL 'feature_flags' table and synchronized to Redis for sub-millisecond evaluation. Clients receive flag state upon authentication and via WebSocket config updates.",
                "prerequisites": "Super Admin access.",
                "browser_steps": [
                    ("Step 1", "Open Feature Flags", "Navigate to Admin -> Settings -> Feature Flags."),
                    ("Step 2", "Locate Feature Flag", "Find flag 'whiteboard_collaboration'."),
                    ("Step 3", "Inspect Current State", "Observe toggle is currently set to OFF (0% rollout)."),
                    ("Step 4", "Configure Percentage Rollout", "Click 'Edit', set rollout percentage to '25%', and enable for role 'mentor'."),
                    ("Step 5", "Save Configuration", "Click 'Apply Flag Changes'."),
                    ("Step 6", "Verify Real-Time Propagation", "Observe status updates to 'Active (25% Canary)' with real-time Redis propagation.")
                ],
                "expected_ui": "List of flags with switches, rollout percentage sliders (0-100%), and role targeting chips.",
                "expected_network": "PUT /api/v1/admin/flags/whiteboard_collaboration with {'enabled': true, 'rollout_pct': 25} returns HTTP 200.",
                "expected_db": "Table 'feature_flags': row updated with enabled=true, rollout_pct=25, updated_at=NOW(). Redis key cache:flags published.",
                "edge_cases": "Disabling a feature flag immediately suppresses the feature in all open browser tabs via WebSocket push without requiring page refresh."
            },
            {
                "id": "SYS-02",
                "title": "System Maintenance Mode & Public Announcement Banner",
                "role": "Super Admin",
                "url": "https://admin-stage.getpromentor.com/admin/settings/announcements",
                "endpoints": "POST /api/v1/admin/maintenance/enable, POST /api/v1/admin/maintenance/disable",
                "business_logic": "Allows administrators to publish global announcement banners (e.g. 'Scheduled database maintenance on Sunday at 2 AM UTC') or place non-admin access in read-only maintenance mode.",
                "architecture": "Stored in Redis key `system:maintenance_mode`. Nginx/Go middleware inspects key: non-admin requests receive HTTP 503 Service Unavailable with friendly maintenance page; admin sessions bypass.",
                "prerequisites": "Super Admin credentials.",
                "browser_steps": [
                    ("Step 1", "Navigate to Maintenance Center", "Go to Admin -> System -> Maintenance & Banners."),
                    ("Step 2", "Configure Announcement Banner", "Select banner type 'Informational (Blue)'."),
                    ("Step 3", "Type Banner Message", "Enter: 'Scheduled platform optimization on Saturday 02:00 UTC. Live video calls will remain unaffected.'"),
                    ("Step 4", "Publish Banner", "Click 'Publish Global Banner'."),
                    ("Step 5", "Verify Public Client", "Open main user app (https://stage.getpromentor.com) and verify blue banner renders across top of every page.")
                ],
                "expected_ui": "Live banner preview box with color themes (Blue Info, Yellow Warning, Red Alert). Sticky top header banner on client app.",
                "expected_network": "POST /api/v1/admin/announcements with {'message': '...', 'level': 'info', 'active': true} returns HTTP 200.",
                "expected_db": "Table 'system_announcements': row inserted with message, level, is_active=true. Redis key `system:active_banner` set.",
                "edge_cases": "When Full Maintenance Mode is engaged, active video calls in progress are granted a 15-minute grace period before room teardown."
            },
            {
                "id": "SYS-03",
                "title": "Email & SMS Template Editor with Variable Substitution",
                "role": "Operations Admin",
                "url": "https://admin-stage.getpromentor.com/admin/settings/templates",
                "endpoints": "GET /api/v1/admin/templates, PUT /api/v1/admin/templates/:id",
                "business_logic": "Enables non-technical operations staff to edit transactional email and SMS copy, customize subject lines, and insert dynamic variables (e.g. `{{.MenteeName}}`, `{{.SessionTime}}`) with live preview.",
                "architecture": "Templates stored in 'notification_templates' table. Compiled using Go `html/template` engine. Sandboxed renderer validates syntax and prevents template injection vulnerabilities.",
                "prerequisites": "Admin session open in template management view.",
                "browser_steps": [
                    ("Step 1", "Open Template Editor", "Go to Admin -> Communications -> Templates."),
                    ("Step 2", "Select Template", "Click 'Booking Confirmation (Mentee)'."),
                    ("Step 3", "Edit Subject Line", "Update subject to 'Your Session with {{.MentorName}} is Confirmed!'."),
                    ("Step 4", "Modify Body Text", "Add paragraph: 'Please join the video room 5 minutes early to test your audio settings.'"),
                    ("Step 5", "Send Test Email", "Enter staff email in 'Send Test' field and click 'Send Preview'."),
                    ("Step 6", "Verify Delivery", "Open Mailpit inbox and verify rendered email contains populated variables.")
                ],
                "expected_ui": "Split-pane editor: Monaco syntax editor on left, responsive live HTML iframe preview on right. Variable helper tags list.",
                "expected_network": "PUT /api/v1/admin/templates/:id with updated template string returns HTTP 200.",
                "expected_db": "Table 'notification_templates': body_html, subject, updated_at=NOW().",
                "edge_cases": "Saving a template with broken template tags (e.g. unclosed `{{.Variable`) triggers syntax validation error and prevents saving."
            },
            {
                "id": "SYS-04",
                "title": "Terms of Service, Privacy Policy & Legal Consent Versioning",
                "role": "Legal / Compliance Admin",
                "url": "https://admin-stage.getpromentor.com/admin/legal",
                "endpoints": "POST /api/v1/admin/legal/publish, GET /api/v1/legal/active",
                "business_logic": "Maintains versioned legal agreements (Terms of Service, Privacy Policy, Mentor Code of Conduct) and forces users to re-consent via modal popup upon major version revisions.",
                "architecture": "Agreements stored in 'legal_documents' with semantic versions (e.g. v2.1). User consent records stored in 'user_consents' table. If active version > user's accepted version, frontend displays blocking consent modal.",
                "prerequisites": "Compliance Admin logged in.",
                "browser_steps": [
                    ("Step 1", "Open Legal Documents", "Go to Admin -> Compliance -> Legal Documents."),
                    ("Step 2", "Create New Version", "Click 'Draft New Revision' under Terms of Service."),
                    ("Step 3", "Increment Version", "Set version to '2.0.0' and check 'Mandatory Re-Consent Required'."),
                    ("Step 4", "Publish New Terms", "Click 'Publish Agreement' and enter admin password confirmation."),
                    ("Step 5", "Verify User Interception", "Switch to regular mentee browser session and refresh. Observe full-screen modal: 'We have updated our Terms of Service. Please review and accept to continue'." )
                ],
                "expected_ui": "Version comparison viewer with strike-through diffs. Modal dialog for end-users with scroll-to-bottom acceptance requirement.",
                "expected_network": "POST /api/v1/admin/legal/publish returns HTTP 201. Client POST /api/v1/legal/consent records acceptance.",
                "expected_db": "Table 'legal_documents': version='2.0.0', is_active=true. Table 'user_consents': user_id, doc_id, ip_address, accepted_at.",
                "edge_cases": "Users cannot interact with any dashboard features until they explicitly check the consent box and click 'Accept'."
            },
            {
                "id": "SYS-05",
                "title": "IP Whitelisting, Blacklisting & Geo-Blocking Security Rules",
                "role": "Security Engineer / Admin",
                "url": "https://admin-stage.getpromentor.com/admin/security/firewall",
                "endpoints": "GET /api/v1/admin/security/ip-rules, POST /api/v1/admin/security/ip-rules",
                "business_logic": "Defends against distributed credential stuffing and malicious botnets by blacklisting malicious CIDR blocks, restricting admin access to corporate VPN IPs, and enforcing OFAC country geo-blocking.",
                "architecture": "IP rules cached in Redis sets `security:blacklist_ips` and `security:admin_whitelist`. Middleware checks client IP (accounting for trusted X-Forwarded-For headers) on every incoming request.",
                "prerequisites": "Security Admin credentials.",
                "browser_steps": [
                    ("Step 1", "Open IP Rules", "Go to Admin -> Security -> IP Access Rules."),
                    ("Step 2", "Click Add Rule", "Click '+ New Security Rule'."),
                    ("Step 3", "Configure Rule", "Select Type 'Blacklist', enter CIDR '198.51.100.0/24', Reason 'Known Credential Stuffing Botnet'."),
                    ("Step 4", "Save Rule", "Click 'Enforce Rule'."),
                    ("Step 5", "Verify Rule Activation", "Verify rule appears in active firewall table with immediate block counter (0 blocks).")
                ],
                "expected_ui": "Firewall rules data table with action badges (Allow, Deny), hit counters, and quick revoke buttons.",
                "expected_network": "POST /api/v1/admin/security/ip-rules returns HTTP 201 Created. Blocked IP receives HTTP 403 Forbidden.",
                "expected_db": "Table 'security_ip_rules': row created with cidr, action='deny', reason, created_by=staff_id. Redis set updated.",
                "edge_cases": "Attempting to add a rule that would lock out the current administrator's own IP is detected and prevented by safeguard logic."
            },
            {
                "id": "SYS-06",
                "title": "Rate Limiting & DDOS Protection Threshold Configuration",
                "role": "Security Engineer / Admin",
                "url": "https://admin-stage.getpromentor.com/admin/security/rate-limits",
                "endpoints": "GET /api/v1/admin/security/rate-limits, PUT /api/v1/admin/security/rate-limits",
                "business_logic": "Allows administrators to dynamically adjust token-bucket rate limiting thresholds for public authentication routes, search endpoints, and checkout APIs to throttle traffic spikes.",
                "architecture": "Implemented with Redis sliding-window log / token bucket. Parameters (requests per minute, burst allowance) configurable per route group (auth: 5/min, api: 60/min, public: 120/min).",
                "prerequisites": "Security Admin access.",
                "browser_steps": [
                    ("Step 1", "Open Rate Limit Settings", "Navigate to Admin -> Security -> Rate Limiting."),
                    ("Step 2", "Inspect Authentication Limit", "Observe current limit: '5 requests / 60 seconds per IP' on /api/v1/auth/login."),
                    ("Step 3", "Adjust Threshold", "Change threshold to '10 requests / 60 seconds' to accommodate corporate NAT gateways."),
                    ("Step 4", "Save Limits", "Click 'Update Rate Limits'."),
                    ("Step 5", "Verify Live Application", "Observe toast: 'Rate limit policies reloaded across all API nodes'.")
                ],
                "expected_ui": "Route group sliders with burst limit input boxes. Live meter showing current rate of rejected 429 requests across cluster.",
                "expected_network": "PUT /api/v1/admin/security/rate-limits returns HTTP 200 with updated policy object.",
                "expected_db": "Table 'system_rate_limits': route_pattern, max_requests, window_seconds updated. Redis config republished.",
                "edge_cases": "Legitimate users hitting a rate limit receive HTTP 429 Too Many Requests with informative `Retry-After: 35` header."
            },
            {
                "id": "SYS-07",
                "title": "Comprehensive Audit Log Inspection with JSON Diff Viewer",
                "role": "Compliance Officer",
                "url": "https://admin-stage.getpromentor.com/admin/audit-logs",
                "endpoints": "GET /api/v1/admin/audit-logs/:id/diff",
                "business_logic": "Enables deep forensic auditing of changes made to user accounts, payout settings, and configuration flags, rendering side-by-side visual diffs highlighting added, removed, and modified keys.",
                "architecture": "Audit log records include `old_values` and `new_values` JSONB columns in PostgreSQL. Client renders graphical diff comparing object structures with syntax coloring (green additions, red deletions).",
                "prerequisites": "Existing audit log entries in system.",
                "browser_steps": [
                    ("Step 1", "Open Audit Trail", "Go to Admin -> Audit Logs."),
                    ("Step 2", "Select Modification Entry", "Click on audit entry for 'User Profile Updated by Admin'."),
                    ("Step 3", "Click View Diff", "Click 'Inspect JSON Diff' button."),
                    ("Step 4", "Analyze Side-by-Side Diff", "Observe red column (Previous State) vs green column (New State) highlighting altered fields."),
                    ("Step 5", "Verify Actor Metadata", "Inspect session ID, staff operator name, and timestamp.")
                ],
                "expected_ui": "Modal dialog featuring Monaco side-by-side diff editor. Green line highlighting for insertions, red for deletions.",
                "expected_network": "GET /api/v1/admin/audit-logs/:id/diff returns HTTP 200 with {'before': {...}, 'after': {...}}.",
                "expected_db": "PostgreSQL query: SELECT old_values, new_values, actor_id FROM audit_logs WHERE id = $1.",
                "edge_cases": "Sensitive values like password hashes and payment tokens are automatically masked as `[REDACTED]` in the audit diff."
            },
            {
                "id": "SYS-08",
                "title": "Data Retention Policies & Automated Pruning Engine",
                "role": "Compliance Admin",
                "url": "https://admin-stage.getpromentor.com/admin/compliance/retention",
                "endpoints": "GET /api/v1/admin/compliance/retention, POST /api/v1/admin/compliance/prune",
                "business_logic": "Automates compliance with European GDPR Article 5(1)(e) storage limitation principles by purging ephemeral data (call telemetry > 90 days, chat attachments > 1 year) according to schedule.",
                "architecture": "Configurable retention rules in 'data_retention_rules' table. Scheduled nightly cron executes batch deletes on partitioned tables with low disk I/O impact. Preserves financial tax records for 7 years.",
                "prerequisites": "Compliance Admin logged in.",
                "browser_steps": [
                    ("Step 1", "Open Data Retention Center", "Go to Admin -> Compliance -> Data Retention."),
                    ("Step 2", "Review Active Rules", "Inspect rules: 'WebRTC Quality Metrics: 90 Days', 'Unread Notifications: 30 Days', 'Financial Ledger: 7 Years (Locked)'."),
                    ("Step 3", "Configure Rule", "Click 'Edit' on 'Ephemeral In-Call Chat Messages', set retention to '60 Days'."),
                    ("Step 4", "Run Dry-Run Prune", "Click 'Dry Run Prune Simulation'."),
                    ("Step 5", "Inspect Dry-Run Results", "Review modal: 'Simulation: 1,420 rows eligible for purge (approx 4.2 MB disk space)'."),
                    ("Step 6", "Save Policy", "Click 'Save Retention Rule'.")
                ],
                "expected_ui": "Retention policy matrix with policy locks on tax records. Dry-run simulator with estimated rows and disk space freed.",
                "expected_network": "POST /api/v1/admin/compliance/prune?dry_run=true returns HTTP 200 with eligible row counts.",
                "expected_db": "Table 'data_retention_rules': table_name, retention_days, is_mandatory. Dry-run runs `SELECT count(*)` without DELETE.",
                "edge_cases": "Financial ledger records have immutable retention flags that prevent deletion even by Super Administrators."
            }
        ]
    }
    chapters.append(ch13)

    # ─── CHAPTER 14: Platform Health, Telemetry & Disaster Recovery (8 features) ───
    ch14 = {
        "id": 14,
        "title": "Platform Health, Telemetry & Disaster Recovery",
        "desc": "Kubernetes readiness and liveness probes, Prometheus metrics scraping, distributed OpenTelemetry tracing, structured JSON logging, Sentry exception monitoring, PostgreSQL WAL archiving, and disaster drills.",
        "features": [
            {
                "id": "OPS-01",
                "title": "Live Health Probe Endpoints (/healthz, /readyz, /livez)",
                "role": "DevOps / SRE Engineer",
                "url": "https://stage.getpromentor.com/healthz",
                "endpoints": "GET /healthz, GET /readyz, GET /livez",
                "business_logic": "Exposes standardized Kubernetes container health probes that verify deep subsystem connectivity (PostgreSQL ping, Redis ping, LiveKit API check) before routing live user traffic.",
                "architecture": "Go HTTP handlers. `/livez` verifies the process is running. `/readyz` executes shallow `SELECT 1` on DB pool and Redis PING with 500ms timeout. Returns HTTP 200 OK or HTTP 503 Service Unavailable.",
                "prerequisites": "Running ProMentor backend service in staging environment.",
                "browser_steps": [
                    ("Step 1", "Open Browser to Healthz", "Navigate to https://stage.getpromentor.com/healthz in browser or curl."),
                    ("Step 2", "Inspect Response Body", "Observe JSON response: `{\"status\":\"UP\",\"checks\":{\"database\":\"UP\",\"redis\":\"UP\",\"livekit\":\"UP\"}}`."),
                    ("Step 3", "Open Readyz Probe", "Navigate to https://stage.getpromentor.com/readyz."),
                    ("Step 4", "Verify HTTP 200", "Verify HTTP status is 200 OK with sub-5ms response time."),
                    ("Step 5", "Verify Pod Status", "Verify container orchestrator marks container healthy and ready for traffic.")
                ],
                "expected_ui": "Clean JSON formatted health check response with component breakdown, timestamps, and uptime seconds.",
                "expected_network": "GET /healthz returns HTTP 200 with Content-Type: application/json.",
                "expected_db": "Zero persistent writes. Executes lightweight `db.PingContext(ctx)`.",
                "edge_cases": "If database connection pool is completely exhausted, `/readyz` immediately returns HTTP 503 so load balancer reroutes traffic."
            },
            {
                "id": "OPS-02",
                "title": "Prometheus Metrics & Grafana Operational Dashboard",
                "role": "DevOps / SRE Engineer",
                "url": "https://stage.getpromentor.com/metrics",
                "endpoints": "GET /metrics",
                "business_logic": "Exposes standardized OpenMetrics/Prometheus time-series instrumentation tracking HTTP request latencies, active WebSocket connections, Go runtime memory allocations, and DB pool saturation.",
                "architecture": "Uses `prometheus/client_golang`. Exposes counters, gauges, and histograms (e.g. `http_request_duration_seconds_bucket`, `active_video_rooms`, `go_goroutines`, `db_pool_open_connections`).",
                "prerequisites": "Backend running with metrics endpoint enabled.",
                "browser_steps": [
                    ("Step 1", "Open Metrics Endpoint", "Navigate to https://stage.getpromentor.com/metrics."),
                    ("Step 2", "Inspect Text Format", "Observe standard Prometheus text format with HELP, TYPE, and metric name/labels."),
                    ("Step 3", "Locate HTTP Request Metric", "Find metric: `http_requests_total{code=\"200\",method=\"POST\",path=\"/api/v1/auth/login\"}`."),
                    ("Step 4", "Locate Memory Gauges", "Find metric: `go_memstats_alloc_bytes` and `go_goroutines`."),
                    ("Step 5", "Open Grafana Dashboard", "Open Grafana staging dashboard and observe live updating dashboards for API throughput and p99 latency.")
                ],
                "expected_ui": "Plaintext Prometheus OpenMetrics scrape feed. Visual Grafana time-series graphs with threshold alert lines.",
                "expected_network": "GET /metrics returns HTTP 200 with Content-Type: text/plain; version=0.0.4.",
                "expected_db": "Internal atomic memory counters scraped in-memory without database overhead.",
                "edge_cases": "Scraping /metrics is protected by internal network rules or basic auth to prevent public exposure of internal topology."
            },
            {
                "id": "OPS-03",
                "title": "Distributed Tracing with OpenTelemetry & Correlation IDs",
                "role": "DevOps / SRE Engineer",
                "url": "https://stage.getpromentor.com/mentee/dashboard",
                "endpoints": "OpenTelemetry gRPC / OTLP exporter, Jaeger / Tempo UI",
                "business_logic": "Propagates unique correlation IDs (e.g. `X-Correlation-ID: c9f1-482a...`) across frontend, API gateway, Go backend, and database queries to enable end-to-end distributed latency tracing.",
                "architecture": "Angular HTTP interceptor attaches `X-Correlation-ID`. Go middleware extracts or generates trace context, creates OpenTelemetry spans for database queries and external calls, and exports to Jaeger/Tempo.",
                "prerequisites": "OpenTelemetry collector or Jaeger active in development environment.",
                "browser_steps": [
                    ("Step 1", "Open DevTools Network", "Open Chrome DevTools -> Network tab on https://stage.getpromentor.com."),
                    ("Step 2", "Trigger API Call", "Click 'Mentors' directory."),
                    ("Step 3", "Inspect Request Headers", "Click on GET /api/v1/mentors. Inspect Headers: verify `X-Correlation-ID: 7b8e-4a11-8521` and `traceparent` headers exist."),
                    ("Step 4", "Open Tracing UI", "Navigate to https://tracing-stage.getpromentor.com (Jaeger Tracing)."),
                    ("Step 5", "Search Trace by Correlation ID", "Paste correlation ID into search. Observe waterfall span timeline showing HTTP routing (12ms) -> PostgreSQL query (4ms) -> JSON serialization (1ms).")
                ],
                "expected_ui": "Gantt-chart waterfall trace breakdown showing microsecond span durations across each internal function call.",
                "expected_network": "All REST responses carry matching `X-Correlation-ID` header for instant debugging correlation.",
                "expected_db": "PostgreSQL queries include SQL comment `/* trace_id=... */` enabling DB query log correlation.",
                "edge_cases": "High-volume health checks and static asset requests are excluded from tracing via sampling rules (10% sampling in production)."
            },
            {
                "id": "OPS-04",
                "title": "Structured JSON Application Log Aggregation",
                "role": "DevOps / SRE Engineer",
                "url": "https://admin-stage.getpromentor.com/admin/logs",
                "endpoints": "stdout / stderr structured logging, Loki / Elastic query",
                "business_logic": "Formats all backend application logs as machine-parseable JSON objects with standardized severity levels (DEBUG, INFO, WARN, ERROR), caller line numbers, and context fields.",
                "architecture": "Uses `uber-go/zap` or standard Go `log/slog`. Emits JSON payloads to stdout containing `timestamp`, `level`, `caller`, `msg`, `correlation_id`, `user_id`, and `duration_ms`. Ingested by Promtail/Fluentbit into Loki.",
                "prerequisites": "Backend service running in terminal or Docker container.",
                "browser_steps": [
                    ("Step 1", "Trigger Error Scenario", "Attempt to submit an invalid login with bad password."),
                    ("Step 2", "Inspect Terminal Logs", "Observe stdout log entry formatted as compact JSON: `{\"level\":\"warn\",\"ts\":\"2026-11-28T21:40:12Z\",\"caller\":\"auth/handler.go:88\",\"msg\":\"failed authentication attempt\",\"email\":\"test@example.com\",\"ip\":\"127.0.0.1\"}`."),
                    ("Step 3", "Open Admin Log Stream", "Go to Admin -> System Logs."),
                    ("Step 4", "Search Logs by Field", "Query `level=error` in log viewer. Verify real-time syntax-colored log cards render.")
                ],
                "expected_ui": "Syntax-highlighted log stream with level filter chips (Red Error, Yellow Warn, Blue Info). Click to expand full JSON tree.",
                "expected_network": "GET /api/v1/admin/logs/stream WebSocket sends structured log records.",
                "expected_db": "Zero database writes; logs stream directly to standard container output streams.",
                "edge_cases": "Personal identifiable information (passwords, credit card numbers, auth tokens) is strictly masked by custom Zap encoders before emitting."
            },
            {
                "id": "OPS-05",
                "title": "Real-Time Sentry Exception Tracking & Crash Reporting",
                "role": "Software Engineering Team",
                "url": "https://stage.getpromentor.com/debug/sentry-test",
                "endpoints": "Sentry DSN integration, POST /api/v1/debug/error",
                "business_logic": "Captures unhandled frontend JavaScript errors and backend panics instantly, alerting on-call engineers via Slack with full stack traces, release versions, and user device context.",
                "architecture": "Integrates Sentry Angular ErrorHandler and Go `sentry-go` panic recovery middleware. Groups identical exceptions by fingerprint. Captures breadcrumbs (previous 10 user clicks and route changes).",
                "prerequisites": "Sentry DSN configured or mock error trigger available.",
                "browser_steps": [
                    ("Step 1", "Open Console", "Open Chrome DevTools Console tab."),
                    ("Step 2", "Simulate Frontend Error", "Click test button 'Trigger Handled Test Error' on debug page."),
                    ("Step 3", "Observe Error Boundary", "Verify UI does not crash to a blank white screen; displays user-friendly fallback card: 'Something went wrong. Our team has been notified'."),
                    ("Step 4", "Inspect Network Call", "Observe background POST request to Sentry ingest endpoint with event payload."),
                    ("Step 5", "Verify Event Details", "Check Sentry dashboard for stack trace pointing to exact TypeScript file and line number.")
                ],
                "expected_ui": "Graceful error boundary component with 'Reload Page' and 'Report Details' buttons instead of raw uncaught JS crashes.",
                "expected_network": "POST to https://sentry.io/api/... carries crash report and breadcrumbs payload.",
                "expected_db": "Zero database impact.",
                "edge_cases": "Identical recurring errors within a short window are debounced and rate-limited to prevent flooding Sentry quotas."
            },
            {
                "id": "OPS-06",
                "title": "PostgreSQL Automated Backup, WAL Archiving & Point-in-Time Recovery",
                "role": "Database Administrator / SRE",
                "url": "https://admin-stage.getpromentor.com/admin/database/backups",
                "endpoints": "GET /api/v1/admin/database/backups, POST /api/v1/admin/database/backup-now",
                "business_logic": "Guarantees zero data loss with continuous Write-Ahead Log (WAL) archiving to cloud storage, enabling point-in-time recovery (PITR) to any second within the past 30 days.",
                "architecture": "PostgreSQL configured with `wal_level = replica` and `archive_mode = on`. Uses pgBackRest or WAL-G streaming WAL segments to S3. Daily automated full snapshot backups taken at 03:00 UTC.",
                "prerequisites": "Database backup management interface open in Admin.",
                "browser_steps": [
                    ("Step 1", "Open Backup Manager", "Go to Admin -> System -> Database Backups."),
                    ("Step 2", "Inspect Backup History", "Review table of daily snapshots: 'Full Backup 2026-11-28 (Size: 420 MB, SHA-256 Verified)'."),
                    ("Step 3", "Check WAL Archive Lag", "Verify WAL sync status: 'Continuous Archiving Active (Lag: 2 seconds)'."),
                    ("Step 4", "Trigger Manual Snapshot", "Click 'Create On-Demand Snapshot' button."),
                    ("Step 5", "Verify Snapshot Completion", "Observe progress bar completes and new verified snapshot row appears.")
                ],
                "expected_ui": "Backup inventory table with timestamp, backup type (Full, Differential), compression ratio, and verification checksum status.",
                "expected_network": "POST /api/v1/admin/database/backup-now returns HTTP 200 with {'snapshot_id': 'snap_...', 'status': 'completed'}.",
                "expected_db": "Invokes `pg_dump` or `pg_basebackup`. Verifies archive integrity using cryptographic SHA-256 hash.",
                "edge_cases": "Automated monthly restore drills restore snapshot to an isolated staging instance and run verification test suite."
            },
            {
                "id": "OPS-07",
                "title": "Redis Cache Failover, Invalidation & Key Space Telemetry",
                "role": "DevOps / SRE Engineer",
                "url": "https://admin-stage.getpromentor.com/admin/system/redis",
                "endpoints": "GET /api/v1/admin/system/redis/info, POST /api/v1/admin/system/redis/flush-cache",
                "business_logic": "Monitors in-memory caching efficiency (hit ratios, key counts, memory fragmentation) and provides administrators with targeted cache purging tools for instant data freshing.",
                "architecture": "Collects Redis `INFO` command stats (used_memory, hit_rate_pct, connected_clients). Purging tools support pattern-based key deletion (e.g. `cache:mentor:*`, `cache:flags`) without flushing entire database.",
                "prerequisites": "Admin session open to Redis management console.",
                "browser_steps": [
                    ("Step 1", "Open Redis Telemetry", "Go to Admin -> System -> Redis Cache."),
                    ("Step 2", "Review Cache KPIs", "Inspect 'Cache Hit Rate (94.2%)', 'Connected Clients (18)', 'Memory Used (68 MB / 512 MB)'."),
                    ("Step 3", "Inspect Key Distribution", "Review bar chart of keys by namespace: sessions (45%), mentors (35%), flags (10%)."),
                    ("Step 4", "Purge Specific Cache", "Select 'Mentor Profiles Cache' and click 'Purge Namespace'."),
                    ("Step 5", "Verify Eviction", "Observe 240 keys evicted instantly; hit rate recalibrates on subsequent mentor directory page visits.")
                ],
                "expected_ui": "Memory gauge speedometer, hit/miss ratio doughnut chart, and namespace eviction action cards.",
                "expected_network": "POST /api/v1/admin/system/redis/flush-cache with {'namespace': 'cache:mentor:*'} returns HTTP 200 with {'keys_evicted': 240}.",
                "expected_db": "Redis command: `SCAN 0 MATCH cache:mentor:* COUNT 100` followed by `UNLINK` for non-blocking asynchronous eviction.",
                "edge_cases": "Dangerous command `FLUSHALL` is locked behind dual-control confirmation with confirmation typing requirements."
            },
            {
                "id": "OPS-08",
                "title": "Disaster Recovery Drill Simulator & High Availability Failover",
                "role": "Lead Infrastructure Architect",
                "url": "https://admin-stage.getpromentor.com/admin/system/dr-simulator",
                "endpoints": "GET /api/v1/admin/dr/status, POST /api/v1/admin/dr/simulate-failover",
                "business_logic": "Empowers operations leads to simulate primary database zone failure or LiveKit SFU node crash in staging environments to validate automated sub-minute failover protocols.",
                "architecture": "Simulates failure by severing network route to primary node. PostgreSQL patroni / replication cluster promotes replica to primary in <15 seconds. Application connection pool reconnects seamlessly.",
                "prerequisites": "Staging environment with multi-node replication cluster active.",
                "browser_steps": [
                    ("Step 1", "Open DR Simulator", "Navigate to Admin -> System -> Disaster Recovery Simulator."),
                    ("Step 2", "Inspect Primary Topology", "Observe topology map: Primary Node (Zone A - Active), Replica 1 (Zone B - Synchronous Standby)."),
                    ("Step 3", "Select Chaos Scenario", "Choose 'Simulate Sudden Primary Zone Outage'."),
                    ("Step 4", "Initiate Failover Test", "Click 'Execute Controlled Failover Test'."),
                    ("Step 5", "Observe Automated Failover", "Watch real-time console: Zone A marked down (t=0s), Replica 1 promoted to Primary (t=8s), Health checks pass (t=12s), Traffic restored with 0 HTTP 500 errors.")
                ],
                "expected_ui": "Interactive visual network topology node diagram. Real-time terminal log box showing failover countdown and RTO/RPO timers.",
                "expected_network": "POST /api/v1/admin/dr/simulate-failover returns HTTP 200 with {'failover_duration_seconds': 12, 'data_loss_rpo_seconds': 0}.",
                "expected_db": "PostgreSQL promotion command: `pg_ctl promote` executed on replica; backend database connection pool triggers automatic reconnect.",
                "edge_cases": "DR drill simulator is strictly disabled in production environments via environment variable `ALLOW_CHAOS_TESTING=false`."
            }
        ]
    }
    chapters.append(ch14)

    print("Chapters 11 to 14 built successfully.")
    return chapters

if __name__ == "__main__":
    chs = get_chapters_11_to_14()
    print(f"Chapters 11 to 14 count: {len(chs)}")
    total_f = sum(len(c['features']) for c in chs)
    print(f"Features count in part 3: {total_f}")
