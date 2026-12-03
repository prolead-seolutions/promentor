#!/usr/bin/env python3
"""
Catalog generator for ProMentor Specification Manual - Part 2 (Chapters 7 to 10).
Defines 32 features across Payouts, Reviews, Goals, and Notifications.
"""

def get_chapters_7_to_10():
    chapters = []

    # ─── CHAPTER 7: Payouts, Invoicing & Financial Operations (8 features) ───
    ch7 = {
        "id": 7,
        "title": "Payouts, Invoicing & Financial Operations",
        "desc": "Stripe Connect onboarding, automated recurring disbursements, on-demand instant payouts, tax compliance (1099-NEC/W-9), KYC verification, and cross-border currency routing.",
        "features": [
            {
                "id": "OUT-01",
                "title": "Stripe Connect Express Onboarding for Mentors",
                "role": "Mentor",
                "url": "https://stage.getpromentor.com/mentor/payouts/setup",
                "endpoints": "POST /api/v1/payouts/connect/onboard, GET /api/v1/payouts/connect/status",
                "business_logic": "Enables mentors to link their bank accounts or debit cards securely via Stripe Connect Express, verifying legal identity, business status, and tax credentials before accepting paid sessions.",
                "architecture": "Creates Stripe Custom/Express account via Accounts API. Generates temporary AccountLink URL for hosted onboarding flow. Webhook account.updated synchronizes payout capabilities (transfers, card_payments) with 'mentor_payout_profiles' table.",
                "prerequisites": "Approved mentor account without connected payout method.",
                "browser_steps": [
                    ("Step 1", "Navigate to Payout Setup", "Log in as Mentor and go to https://stage.getpromentor.com/mentor/payouts/setup."),
                    ("Step 2", "Initiate Onboarding", "Click 'Connect Bank Account with Stripe' button."),
                    ("Step 3", "Complete Stripe Flow", "In Stripe Connect screen, enter mobile phone, bank routing/account numbers, and SSN/Tax ID."),
                    ("Step 4", "Redirect to ProMentor", "Observe return redirect to /mentor/payouts/success."),
                    ("Step 5", "Verify Connected Status", "Observe payout status pill changes from 'Action Required' to green 'Payouts Enabled'.")
                ],
                "expected_ui": "Clear onboarding checklist. Return screen displays connected bank name (e.g. 'Chase ****1234') and green verified shield icon.",
                "expected_network": "POST /api/v1/payouts/connect/onboard returns HTTP 200 with {'stripe_url': 'https://connect.stripe.com/setup/s/...'}. GET status verifies payouts_enabled=true.",
                "expected_db": "Table 'mentor_payout_profiles': stripe_connect_id stored, payouts_enabled=true, details_submitted=true.",
                "edge_cases": "If Stripe requests additional identity verification documents, dashboard displays amber notice: 'Additional verification required by Stripe'."
            },
            {
                "id": "OUT-02",
                "title": "Automated Weekly / Monthly Direct Deposit Payouts",
                "role": "Mentor / Financial Engine",
                "url": "https://stage.getpromentor.com/mentor/payouts",
                "endpoints": "Cron worker, GET /api/v1/mentor/payouts/history",
                "business_logic": "Automatically transfers cleared mentor earnings from platform payable balance to the mentor's bank account on a scheduled cadence (weekly on Fridays or monthly on the 1st) with zero transfer fees.",
                "architecture": "A scheduled Go cron worker sweeps 'mentor_balances' for balances > $25.00 with cleared funds. Initiates Stripe Transfer to connected account. Generates payout record in 'payout_transfers' table with ledger audit tracking.",
                "prerequisites": "Mentor with cleared platform balance of at least $100.00.",
                "browser_steps": [
                    ("Step 1", "Open Payouts Overview", "Navigate to https://stage.getpromentor.com/mentor/payouts."),
                    ("Step 2", "Inspect Upcoming Payout Card", "Verify 'Next Scheduled Payout' shows 'Friday, Dec 5' with estimated amount '$450.00'."),
                    ("Step 3", "Review Payout Cadence", "Click 'Edit Payout Schedule' and verify selection between 'Weekly' and 'Monthly'."),
                    ("Step 4", "Inspect Historical Payouts", "Review table below showing past completed bank transfers with reference IDs.")
                ],
                "expected_ui": "Upcoming payout summary card with progress bar showing accrual. History table with Date, Amount, Destination, and Status badge 'Paid'.",
                "expected_network": "GET /api/v1/mentor/payouts/history returns HTTP 200 with list of completed and in-transit payout batches.",
                "expected_db": "Table 'payout_transfers': row created with stripe_transfer_id, amount_cents, status='in_transit'. Table 'financial_ledger': Debit Mentor Payable, Credit Bank Clearing.",
                "edge_cases": "Balances below minimum payout threshold ($25.00) roll over automatically to the following payout cycle without penalty."
            },
            {
                "id": "OUT-03",
                "title": "On-Demand Instant Payout with Fee Deduction",
                "role": "Mentor",
                "url": "https://stage.getpromentor.com/mentor/payouts",
                "endpoints": "POST /api/v1/mentor/payouts/instant",
                "business_logic": "Gives mentors immediate access to their earned funds within 30 minutes to eligible debit cards, deducting a standard 1.5% instant transfer convenience fee.",
                "architecture": "Validates mentor eligibility and debit card support. Creates Stripe Payout with method='instant'. Calculates 1.5% fee (min $0.50). Balances updated atomically in PostgreSQL with double-entry ledger entries.",
                "prerequisites": "Mentor with eligible debit card and available cleared balance > $50.00.",
                "browser_steps": [
                    ("Step 1", "Locate Instant Payout", "On Payouts page, click 'Transfer Funds Instantly'."),
                    ("Step 2", "Review Fee Breakdown", "Modal displays: 'Available: $300.00 | Instant Fee (1.5%): -$4.50 | Net Deposit: $295.50'."),
                    ("Step 3", "Confirm Destination Card", "Select connected Visa Debit card ending in 4482."),
                    ("Step 4", "Confirm Transfer", "Click 'Confirm Instant Transfer' button."),
                    ("Step 5", "Verify Instant Success", "Observe success screen: 'Funds are on the way to your card in minutes'. Available balance updates to $0.00.")
                ],
                "expected_ui": "Instant transfer modal with clear fee disclosure. Upon completion, confetti animation and transaction receipt with reference number.",
                "expected_network": "POST /api/v1/mentor/payouts/instant with {'amount_cents': 30000} returns HTTP 200 with {'payout_id': 'po_...', 'net_amount': 29550}.",
                "expected_db": "Table 'payout_transfers': type='instant', fee_cents=450, status='paid'. Table 'mentor_balances': available_cents decremented by 30000.",
                "edge_cases": "If the destination bank does not support Stripe Instant Payouts, interface disables button and displays informative tooltip."
            },
            {
                "id": "OUT-04",
                "title": "Mentor Earnings Dashboard & Historical Analytics",
                "role": "Mentor",
                "url": "https://stage.getpromentor.com/mentor/earnings",
                "endpoints": "GET /api/v1/mentor/earnings/analytics?range=year",
                "business_logic": "Provides mentors with actionable business intelligence regarding gross revenue, net profit, average hourly rate realized, repeat mentee rate, and seasonal earnings trends.",
                "architecture": "Aggregates completed sessions and ledger entries using PostgreSQL window functions and time-bucket aggregations. Caches monthly rollups in Redis for sub-50ms dashboard page load speeds.",
                "prerequisites": "Mentor with at least 5 completed sessions across multiple months.",
                "browser_steps": [
                    ("Step 1", "Open Earnings Dashboard", "Go to https://stage.getpromentor.com/mentor/earnings."),
                    ("Step 2", "Toggle Time Horizon", "Click 'Year-to-Date' toggle on date filter."),
                    ("Step 3", "Inspect KPI Cards", "Review 'Total Gross Revenue' ($4,200), 'Net Earnings' ($3,570), 'Hours Coached' (28 hrs)."),
                    ("Step 4", "Analyze Bar Chart", "Hover over monthly bar chart to inspect earnings breakdown by month."),
                    ("Step 5", "Export CSV", "Click 'Export Raw Data (CSV)' and verify file downloads.")
                ],
                "expected_ui": "Interactive SVG/Chart.js bar and line charts. Metric cards with percentage change indicators (+18% vs last quarter).",
                "expected_network": "GET /api/v1/mentor/earnings/analytics returns HTTP 200 with structured time-series data and summary metrics.",
                "expected_db": "PostgreSQL query: SELECT date_trunc('month', created_at), sum(net_amount_cents) FROM mentor_earnings WHERE mentor_id = $1 GROUP BY 1.",
                "edge_cases": "Brand new mentor with zero sessions sees empty state graphic with coaching tips on how to book initial clients."
            },
            {
                "id": "OUT-05",
                "title": "Tax Document Generation (1099-NEC & W-9 Verification)",
                "role": "Mentor",
                "url": "https://stage.getpromentor.com/mentor/tax",
                "endpoints": "GET /api/v1/tax/documents, POST /api/v1/tax/w9-submit",
                "business_logic": "Automates US and international tax compliance by collecting electronic W-9/W-8BEN certifications and automatically generating IRS Form 1099-NEC for US mentors earning >= $600/year.",
                "architecture": "Integrates Stripe Tax / Tax1099 API. Encrypts Tax Identification Numbers (TIN/SSN) using AES-256-GCM. Stores annual tax records in 'tax_documents' table with cryptographic tamper seals.",
                "prerequisites": "Mentor who has crossed the $600 annual threshold or needs to submit initial tax forms.",
                "browser_steps": [
                    ("Step 1", "Navigate to Tax Center", "Go to Mentor Settings -> Tax Documents & W-9."),
                    ("Step 2", "Inspect W-9 Status", "Verify status: 'W-9 Certified on File'."),
                    ("Step 3", "Locate Annual Tax Form", "Find '2025 Form 1099-NEC (Nonemployee Compensation)' row."),
                    ("Step 4", "Download Tax Form", "Click 'Download Form 1099 PDF'."),
                    ("Step 5", "Verify Document Contents", "Open PDF and verify correct legal name, masked TIN (***-**-1234), and Box 1 nonemployee compensation amount.")
                ],
                "expected_ui": "Formal tax portal layout. Masked SSN inputs. Status badges for IRS electronic filing verification.",
                "expected_network": "GET /api/v1/tax/documents returns HTTP 200 with list of available tax year forms. PDF downloaded via signed URL.",
                "expected_db": "Table 'tax_profiles': tin_encrypted, legal_name, address, w9_certified_at. Table 'tax_documents': tax_year=2025, box1_amount_cents.",
                "edge_cases": "If mentor fails to provide W-9 upon crossing $600 threshold, system applies automated payout freeze with prominent reminder."
            },
            {
                "id": "OUT-06",
                "title": "Bank Account Verification & Micro-Deposit Confirmation",
                "role": "Mentor",
                "url": "https://stage.getpromentor.com/mentor/payouts/verify",
                "endpoints": "POST /api/v1/payouts/micro-deposits/verify",
                "business_logic": "Validates manual ACH bank accounts through two small test deposits (micro-deposits under $1.00) when instant open-banking Plaid login is unavailable.",
                "architecture": "Stripe issues two random micro-deposits to mentor's bank account. Mentor receives deposits in 1-2 business days and inputs exact cent amounts. Backend validates amounts against Stripe API to unlock payouts.",
                "prerequisites": "Mentor who linked bank manually via routing and account number.",
                "browser_steps": [
                    ("Step 1", "Open Verification Page", "Go to https://stage.getpromentor.com/mentor/payouts/verify."),
                    ("Step 2", "Inspect Verification State", "Review banner: 'Micro-deposits initiated on Nov 26. Check your bank statement'."),
                    ("Step 3", "Input Deposit Amounts", "Enter Deposit 1: '$0.32' and Deposit 2: '$0.45'."),
                    ("Step 4", "Submit Verification", "Click 'Verify Bank Account' button."),
                    ("Step 5", "Verify Activation", "Observe success toast: 'Bank account verified successfully. Payouts are now active.'")
                ],
                "expected_ui": "Clean two-input form for cents. Visual illustration of a sample bank statement line item.",
                "expected_network": "POST /api/v1/payouts/micro-deposits/verify with {'amounts': [32, 45]} returns HTTP 200 with {'verified': true}.",
                "expected_db": "Table 'mentor_payout_profiles': bank_verified=true, verified_at=NOW().",
                "edge_cases": "Entering incorrect deposit amounts 3 times locks the account verification and prompts the user to re-link bank details."
            },
            {
                "id": "OUT-07",
                "title": "Payout Hold & KYC Identity Fraud Flagging",
                "role": "Financial Engine / Admin",
                "url": "https://stage.getpromentor.com/mentor/payouts",
                "endpoints": "GET /api/v1/payouts/hold-status",
                "business_logic": "Automated platform defense that temporarily suspends payouts when suspicious velocity, IP geolocation anomalies, or sudden chargeback spikes are detected.",
                "architecture": "Risk scoring engine evaluates each payout batch. If risk score > threshold, status transitions to 'flagged_hold'. Webhook alerts compliance team; mentor interface presents secure KYC document upload flow.",
                "prerequisites": "Mentor account flagged by automated risk heuristic.",
                "browser_steps": [
                    ("Step 1", "Log in as Flagged Mentor", "Log in to mentor account under risk review."),
                    ("Step 2", "Observe Security Notice", "Notice amber security card on Payouts tab: 'Payouts temporarily paused for security review'."),
                    ("Step 3", "Click Resolve Review", "Click 'Upload ID Verification' button in card."),
                    ("Step 4", "Submit Verification Doc", "Upload passport or driver's license scan via secure modal."),
                    ("Step 5", "Inspect Confirmation", "Review message: 'Documents received. Our compliance team verifies within 24 hours.'")
                ],
                "expected_ui": "Professional, respectful security notice banner with direct resolution action. Secure document uploader with encryption indicator.",
                "expected_network": "GET /api/v1/payouts/hold-status returns HTTP 200 with {'hold_active': true, 'reason': 'kyc_verification_pending'}.",
                "expected_db": "Table 'payout_holds': row created with mentor_id, reason, status='under_review'.",
                "edge_cases": "Sessions can continue to be delivered normally during a payout hold; only outbound bank disbursements are held."
            },
            {
                "id": "OUT-08",
                "title": "Multi-Currency Payout Routing & Cross-Border Compliance",
                "role": "International Mentor",
                "url": "https://stage.getpromentor.com/mentor/payouts/settings",
                "endpoints": "GET /api/v1/payouts/currencies, PUT /api/v1/payouts/currency-routing",
                "business_logic": "Enables mentors in 40+ countries to receive payouts in their home currency (EUR, GBP, CAD, INR, etc.) through local clearing rails (SEPA, BACS, EFT) to minimize wire fees.",
                "architecture": "Utilizes Stripe Cross-Border Payouts. Converts base platform funds to local destination currency using wholesale interbank FX rates. Records applied FX rate and local currency amounts in transfer records.",
                "prerequisites": "Mentor residing outside the United States with verified international bank account.",
                "browser_steps": [
                    ("Step 1", "Open Payout Currency Settings", "Navigate to Mentor Settings -> Payout Currency."),
                    ("Step 2", "Select Local Currency", "Choose 'British Pound (GBP £)' for UK bank account."),
                    ("Step 3", "Review FX Terms", "Inspect note: 'Converted at interbank rate at time of transfer with SEPA/BACS direct deposit'."),
                    ("Step 4", "Save Configuration", "Click 'Save Currency Preference'."),
                    ("Step 5", "Verify Payout Estimate", "Verify next payout displays both USD earned and estimated GBP deposit amount.")
                ],
                "expected_ui": "Country and currency selector with local bank requirement hints (e.g. IBAN/BIC for EU, Sort Code for UK).",
                "expected_network": "PUT /api/v1/payouts/currency-routing with {'destination_currency': 'GBP'} returns HTTP 200.",
                "expected_db": "Table 'mentor_payout_profiles': payout_currency='GBP', routing_rail='bacs'.",
                "edge_cases": "Currency conversion rates fluctuate until the exact moment of transfer settlement, clearly disclosed to the user."
            }
        ]
    }
    chapters.append(ch7)

    # ─── CHAPTER 8: Reviews, Ratings & Reputation System (8 features) ───
    ch8 = {
        "id": 8,
        "title": "Reviews, Ratings & Reputation System",
        "desc": "Post-session verified mentee ratings, multi-dimensional feedback scoring, mentor response workflows, automated moderation, reputation badges, and NPS surveys.",
        "features": [
            {
                "id": "REV-01",
                "title": "Post-Session Verified Mentee Rating & Review Flow",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/sessions/:id/review",
                "endpoints": "POST /api/v1/reviews, GET /api/v1/reviews/pending",
                "business_logic": "Only mentees who have completed a verified, paid session can submit a review, preventing review manipulation and fake testimonials.",
                "architecture": "Requires session status='completed' and review_submitted=false. Inserts review record into 'reviews' table. Triggers recalculation of mentor's aggregate rating and review count in background worker.",
                "prerequisites": "Completed session with no existing review.",
                "browser_steps": [
                    ("Step 1", "Access Review Form", "Navigate to /mentee/sessions and click 'Leave Review' on completed session card."),
                    ("Step 2", "Select Overall Rating", "Hover over star rating widget and click 5 stars."),
                    ("Step 3", "Write Review Body", "Type rich testimonial: 'Dr. Elena provided exceptional guidance on distributed consensus algorithms and raft protocols. Highly recommend!'."),
                    ("Step 4", "Select Quick Tags", "Click highlight pills: 'Practical Advice', 'Clear Explanations', 'Punctual'."),
                    ("Step 5", "Submit Review", "Click 'Publish Review' button."),
                    ("Step 6", "Verify Confirmation", "Observe toast notification and review appears on mentor's public profile.")
                ],
                "expected_ui": "Interactive gold stars that illuminate on hover. Character counter for review textarea (min 20, max 1000 chars).",
                "expected_network": "POST /api/v1/reviews with {'session_id': 'uuid', 'rating': 5, 'content': '...', 'tags': [...]} returns HTTP 201 Created.",
                "expected_db": "Table 'reviews': row created with mentee_id, mentor_id, session_id, rating=5. Table 'sessions': review_id linked. Table 'user_profiles': mentor avg_rating recalculated.",
                "edge_cases": "Attempting to review a session that was canceled or disputed returns HTTP 400: 'Reviews can only be submitted for completed sessions'."
            },
            {
                "id": "REV-02",
                "title": "Weighted Multi-Dimension Scoring (Knowledge, Communication, Punctuality)",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/sessions/:id/review",
                "endpoints": "POST /api/v1/reviews/detailed",
                "business_logic": "Collects granular sub-ratings across 3 key competencies: Subject Knowledge, Communication Clarity, and Punctuality, providing mentors with nuanced coaching feedback.",
                "architecture": "Sub-scores stored in 'review_dimension_scores' table. Aggregated via weighted arithmetic mean. Exposes breakdown radar chart data on mentor's public profile.",
                "prerequisites": "Session completed and ready for evaluation.",
                "browser_steps": [
                    ("Step 1", "Open Detailed Rating Section", "In review form, expand 'Rate Specific Areas' accordion."),
                    ("Step 2", "Rate Subject Knowledge", "Select 5/5 stars for 'Subject Matter Expertise'."),
                    ("Step 3", "Rate Communication", "Select 5/5 stars for 'Communication & Active Listening'."),
                    ("Step 4", "Rate Punctuality", "Select 4/5 stars for 'Punctuality & Time Management'."),
                    ("Step 5", "Save & Submit", "Click 'Complete Review'.")
                ],
                "expected_ui": "Three distinct slider or star groups. Dynamic feedback labels ('Outstanding', 'Very Good', 'Good', 'Fair').",
                "expected_network": "POST payload includes: {'dimensions': {'knowledge': 5, 'communication': 5, 'punctuality': 4}}.",
                "expected_db": "Table 'review_dimension_scores': rows inserted for each dimension. Mentor aggregated sub-scores updated.",
                "edge_cases": "Skipping sub-scores is allowed; overall rating is mandatory."
            },
            {
                "id": "REV-03",
                "title": "Mentor Public Review Showcase with Filtering & Sorting",
                "role": "Public / Mentee",
                "url": "https://stage.getpromentor.com/mentors/:id#reviews",
                "endpoints": "GET /api/v1/mentors/:id/reviews?sort=recent&rating=all",
                "business_logic": "Allows prospective mentees to browse all historical reviews left for a mentor, filter by star rating (5, 4, 3, 2, 1), and sort by most recent or most helpful.",
                "architecture": "Paginated queries against 'reviews' table joined with 'users' for verified mentee display name and avatar. Redis cache with 15-minute invalidation on new review.",
                "prerequisites": "Mentor with at least 10 historical reviews.",
                "browser_steps": [
                    ("Step 1", "Open Mentor Profile", "Go to mentor profile page and scroll to 'Client Reviews' section."),
                    ("Step 2", "Inspect Rating Distribution", "Review bar chart breakdown: 85% 5-star, 12% 4-star, 3% 3-star."),
                    ("Step 3", "Filter by 5 Stars", "Click '5 Stars' filter chip."),
                    ("Step 4", "Sort by Most Helpful", "Change sort dropdown from 'Most Recent' to 'Most Helpful'."),
                    ("Step 5", "Verify List Updates", "Observe list filters instantaneously to top-rated helpful reviews.")
                ],
                "expected_ui": "Histogram rating breakdown. Review cards display mentee first name, verified booking badge, star rating, date, and review text.",
                "expected_network": "GET /api/v1/mentors/:id/reviews?rating=5&sort=helpful returns HTTP 200 with filtered JSON list.",
                "expected_db": "PostgreSQL query: SELECT * FROM reviews WHERE mentor_id = $1 AND rating = 5 ORDER BY helpful_votes DESC LIMIT 10.",
                "edge_cases": "Mentee last names are automatically abbreviated (e.g. 'David K.') to protect personal privacy."
            },
            {
                "id": "REV-04",
                "title": "Mentor Public Response & Clarification Workflow",
                "role": "Mentor",
                "url": "https://stage.getpromentor.com/mentor/reviews",
                "endpoints": "POST /api/v1/reviews/:id/response",
                "business_logic": "Empowers mentors to write a single public response to a client review, enabling them to thank the mentee or professionally address constructive feedback.",
                "architecture": "Enforces that only the reviewed mentor can post a response. One response per review allowed. Response text sanitized and linked via foreign key in 'review_responses' table.",
                "prerequisites": "Mentor logged in with a received review that has not yet been answered.",
                "browser_steps": [
                    ("Step 1", "Open Received Reviews", "Go to Mentor Dashboard -> Reviews."),
                    ("Step 2", "Locate Review", "Find review from 'Alex M.'."),
                    ("Step 3", "Click Reply", "Click 'Reply to Review' button."),
                    ("Step 4", "Type Response", "In reply box, type: 'Thank you Alex! It was a pleasure discussing Go microservices with you. Best of luck with your system migration!'."),
                    ("Step 5", "Publish Response", "Click 'Post Response'."),
                    ("Step 6", "Verify Public View", "Observe indented mentor response appears beneath review with 'Mentor Response' badge.")
                ],
                "expected_ui": "Indented nested card beneath review with mentor avatar, name, and timestamp. Edit option available for 24 hours.",
                "expected_network": "POST /api/v1/reviews/:id/response with {'content': '...'} returns HTTP 201 Created.",
                "expected_db": "Table 'review_responses': row inserted with review_id, mentor_id, content, created_at.",
                "edge_cases": "Attempting to post a second response to the same review returns HTTP 409 Conflict: 'A response has already been submitted'."
            },
            {
                "id": "REV-05",
                "title": "Review Moderation, Inappropriate Content Flagging & Filter",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/mentors/:id#reviews",
                "endpoints": "POST /api/v1/reviews/:id/flag",
                "business_logic": "Protects community standards by screening reviews through automated profanity/PII filters and allowing mentors or users to flag suspicious, abusive, or extortionist reviews.",
                "architecture": "Asynchronous NLP classifier scans review text on submission for profanity, hate speech, phone numbers, and emails. Flagged reviews enter 'moderation_queue' with status='under_review' and are hidden until approved.",
                "prerequisites": "Public mentor page with review to flag.",
                "browser_steps": [
                    ("Step 1", "Locate Flag Action", "Hover over review card and click three-dots menu -> 'Flag Review'."),
                    ("Step 2", "Select Reason", "Choose 'Contains Personal Information or Inappropriate Language'."),
                    ("Step 3", "Submit Flag", "Click 'Submit for Moderation'."),
                    ("Step 4", "Inspect UI Toast", "Toast displays: 'Review has been submitted to trust & safety team for evaluation.'")
                ],
                "expected_ui": "Flag modal with clear community guideline references. Confirmation toast notification.",
                "expected_network": "POST /api/v1/reviews/:id/flag returns HTTP 201 with {'flag_id': 'uuid', 'status': 'queued'}.",
                "expected_db": "Table 'review_flags': row inserted with review_id, flagged_by_user_id, reason, status='pending'.",
                "edge_cases": "Automated filter automatically redacts phone numbers and email addresses before public display."
            },
            {
                "id": "REV-06",
                "title": "Mentor Badges, Superhost Tiers & Performance Levels",
                "role": "System / Mentor",
                "url": "https://stage.getpromentor.com/mentors/:id",
                "endpoints": "Cron worker, GET /api/v1/mentors/:id/badges",
                "business_logic": "Awards automated recognition badges (e.g. 'Top Rated Mentor', 'Quick Responder', '100+ Sessions') to incentivize mentor responsiveness and excellence.",
                "architecture": "Daily evaluation job computes metrics: rating >= 4.9, response rate >= 95%, completion rate >= 98%, sessions >= 25. Inserts badges into 'mentor_badges' table and caches in Redis.",
                "prerequisites": "Mentor meeting criteria for 'Top Rated' badge.",
                "browser_steps": [
                    ("Step 1", "Open Mentor Profile", "Navigate to mentor profile page."),
                    ("Step 2", "Inspect Badges Row", "Look beneath mentor headline for badge pills."),
                    ("Step 3", "Hover on Top Rated Badge", "Hover over gold crown badge 'Top Rated Mentor'."),
                    ("Step 4", "Read Badge Tooltip", "Tooltip displays: 'Maintained 4.9+ star rating across 50+ completed mentorship sessions'."),
                    ("Step 5", "Inspect Quick Responder Badge", "Hover over lightning bolt badge: 'Responds to messages in under 1 hour'.")
                ],
                "expected_ui": "Distinctive colored badge pills with SVG icons (gold crown, blue lightning bolt, purple graduation cap).",
                "expected_network": "GET /api/v1/mentors/:id/badges returns HTTP 200 with list of earned badges and award dates.",
                "expected_db": "Table 'mentor_badges': row with mentor_id, badge_type='top_rated', awarded_at.",
                "edge_cases": "If a mentor's rating falls below 4.8, the 'Top Rated' badge is automatically unassigned on the next nightly evaluation run."
            },
            {
                "id": "REV-07",
                "title": "Mentee Private Feedback & Internal NPS Surveys",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/sessions/:id/review",
                "endpoints": "POST /api/v1/feedback/private",
                "business_logic": "Collects confidential feedback visible only to ProMentor operations and not shared with the mentor, measuring Net Promoter Score (NPS) and platform audio/video satisfaction.",
                "architecture": "Stored in 'private_feedback' table with anonymous indexing options. Used for cohort analytics and audio/video provider benchmarking.",
                "prerequisites": "Completed session review flow.",
                "browser_steps": [
                    ("Step 1", "Locate Private Feedback Section", "On page 2 of review flow, observe 'Private Feedback for ProMentor'."),
                    ("Step 2", "Answer NPS Question", "On scale of 0 to 10: 'How likely are you to recommend ProMentor to a friend?', click '10'."),
                    ("Step 3", "Rate Video Quality", "Rate WebRTC Call Quality: 5 stars."),
                    ("Step 4", "Provide Improvement Note", "Type optional comment: 'The code editor was fantastic.'"),
                    ("Step 5", "Submit Private Feedback", "Click 'Finish'.")
                ],
                "expected_ui": "Numbered scale 0-10 with color gradient (red 0 to green 10). Lock icon indicating private confidentiality.",
                "expected_network": "POST /api/v1/feedback/private with {'nps_score': 10, 'video_quality': 5, 'notes': '...'} returns HTTP 201.",
                "expected_db": "Table 'private_feedback': row inserted with session_id, nps_score=10, is_anonymous=false.",
                "edge_cases": "Private feedback is strictly excluded from mentor-facing API endpoints."
            },
            {
                "id": "REV-08",
                "title": "Automated Testimonial Sharing & Social Media Snippets",
                "role": "Mentor",
                "url": "https://stage.getpromentor.com/mentor/reviews",
                "endpoints": "GET /api/v1/reviews/:id/social-card",
                "business_logic": "Allows mentors to generate beautiful, branded graphic cards from their 5-star reviews with 1 click to share on LinkedIn, Twitter/X, and personal portfolios.",
                "architecture": "Server-side SVG/Canvas template generator renders high-res 1200x630 OpenGraph image containing review quote, star icons, mentor headshot, and ProMentor branding. Generates direct LinkedIn share link.",
                "prerequisites": "Mentor with at least one 5-star review.",
                "browser_steps": [
                    ("Step 1", "Open Reviews Management", "Navigate to Mentor Dashboard -> Reviews."),
                    ("Step 2", "Click Share Card", "On a 5-star review card, click 'Share Testimonial' button."),
                    ("Step 3", "Preview Social Card", "Modal displays rendered 1200x630 card preview."),
                    ("Step 4", "Select LinkedIn Share", "Click 'Share to LinkedIn' or 'Download Image'."),
                    ("Step 5", "Verify File Download", "Observe high-resolution PNG image 'testimonial_alex_m.png' downloads.")
                ],
                "expected_ui": "Card preview modal with theme choices (Dark Indigo, Light Slate, Minimal). One-click social share buttons.",
                "expected_network": "GET /api/v1/reviews/:id/social-card?format=png returns HTTP 200 with image/png binary stream.",
                "expected_db": "Table 'social_shares': logs mentor_id, review_id, platform='linkedin'.",
                "edge_cases": "Long reviews (>200 characters) are intelligently truncated with an ellipsis while preserving core praise."
            }
        ]
    }
    chapters.append(ch8)

    # ─── CHAPTER 9: Goal Setting, Action Plans & Milestones (8 features) ───
    ch9 = {
        "id": 9,
        "title": "Mentorship Goal Setting, Action Plans & Milestones",
        "desc": "Collaborative goal roadmaps, milestone tracking with target dates, actionable task checklists, resource libraries, skill competency radars, and achievement certificates.",
        "features": [
            {
                "id": "GOAL-01",
                "title": "Collaborative Mentee-Mentor Goal Creation & Roadmapping",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/mentee/goals",
                "endpoints": "POST /api/v1/goals, GET /api/v1/goals/me",
                "business_logic": "Enables mentees and their mentors to establish high-level strategic career goals (e.g. 'Transition from Mid to Senior Staff Engineer in 6 Months') with target completion dates.",
                "architecture": "Goals stored in 'mentorship_goals' table. Supports co-ownership where both mentee and mentor have edit permissions. Real-time updates delivered via WebSocket.",
                "prerequisites": "Authenticated mentee with active mentor relationship.",
                "browser_steps": [
                    ("Step 1", "Open Goals App", "Go to https://stage.getpromentor.com/mentee/goals."),
                    ("Step 2", "Click Create Goal", "Click '+ New Career Goal' button."),
                    ("Step 3", "Fill Goal Title", "Enter 'Master Kubernetes & Cloud-Native Architecture'."),
                    ("Step 4", "Assign Mentor", "Select 'Dr. Elena Rostova' as coaching mentor."),
                    ("Step 5", "Set Target Date", "Pick date 6 months in the future."),
                    ("Step 6", "Save Goal", "Click 'Create Goal Roadmap'.")
                ],
                "expected_ui": "Roadmap view with progress meter (0% complete). Goal card displays title, target date badge, and assigned mentor avatar.",
                "expected_network": "POST /api/v1/goals with {'title': '...', 'target_date': '2027-05-30', 'mentor_id': 'uuid'} returns HTTP 201 Created.",
                "expected_db": "Table 'mentorship_goals': row inserted with id, mentee_id, mentor_id, title, progress_pct=0, status='in_progress'.",
                "edge_cases": "Setting a target date in the past is rejected by client and server validation with HTTP 422: 'Target date must be in the future'."
            },
            {
                "id": "GOAL-02",
                "title": "Milestone Tracking with Due Dates & Status Transitions",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/mentee/goals/:id",
                "endpoints": "POST /api/v1/goals/:id/milestones, PATCH /api/v1/milestones/:id",
                "business_logic": "Deconstructs broad goals into sequential chronological milestones (e.g. 'Complete CKA Certification Exam', 'Build Multi-Cluster Ingress Lab').",
                "architecture": "Milestones stored in 'goal_milestones' table with foreign key to 'mentorship_goals'. Progress percentage on parent goal recalculates dynamically based on milestone completions.",
                "prerequisites": "Existing career goal with roadmap view open.",
                "browser_steps": [
                    ("Step 1", "Open Goal Roadmap", "Navigate to /mentee/goals/:id."),
                    ("Step 2", "Click Add Milestone", "Click '+ Add Milestone' button on timeline."),
                    ("Step 3", "Enter Milestone Details", "Type 'Deploy High-Availability Postgres on K8s', set due date in 3 weeks."),
                    ("Step 4", "Save Milestone", "Click 'Save Milestone'."),
                    ("Step 5", "Mark Milestone Complete", "Click checkbox next to completed milestone. Observe celebration checkmark and progress bar increases to 50%.")
                ],
                "expected_ui": "Vertical timeline with milestone nodes. Completed nodes turn solid indigo with checkmark icon. Progress bar fills with smooth animation.",
                "expected_network": "PATCH /api/v1/milestones/:id with {'status': 'completed'} returns HTTP 200 with updated parent goal progress.",
                "expected_db": "Table 'goal_milestones': status='completed', completed_at=NOW(). Table 'mentorship_goals': progress_pct updated from 0 to 50.",
                "edge_cases": "Unchecking a completed milestone cleanly reverts status to 'in_progress' and decreases parent progress percentage."
            },
            {
                "id": "GOAL-03",
                "title": "Action Item Task Checklist with In-Session Linkage",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/mentee/goals/:id",
                "endpoints": "POST /api/v1/milestones/:id/tasks, PUT /api/v1/tasks/:id",
                "business_logic": "Allows mentors to assign concrete weekly action items during video calls that automatically link to the mentee's overarching goals.",
                "architecture": "Tasks stored in 'goal_tasks' table. Can be linked to a specific session_id for origin traceability. Due dates dispatch reminder notifications.",
                "prerequisites": "Milestone created under an active goal.",
                "browser_steps": [
                    ("Step 1", "Expand Milestone Tasks", "Click 'View Tasks' accordion on milestone card."),
                    ("Step 2", "Add Task", "Type 'Read Chapter 4 of Designing Data-Intensive Applications' in quick-add input."),
                    ("Step 3", "Assign Due Date", "Set due date for upcoming Tuesday."),
                    ("Step 4", "Press Enter", "Press Enter to save task."),
                    ("Step 5", "Toggle Completion", "Click checkbox to complete task.")
                ],
                "expected_ui": "Clean to-do list with drag-and-drop reordering handles. Strikethrough animation when checked off.",
                "expected_network": "POST /api/v1/milestones/:id/tasks returns HTTP 201. PUT /api/v1/tasks/:id with {'completed': true} returns HTTP 200.",
                "expected_db": "Table 'goal_tasks': row inserted with milestone_id, title, due_date, is_completed=false.",
                "edge_cases": "Mentors can assign tasks directly inside the video meeting room, appearing synchronously in the mentee's task feed."
            },
            {
                "id": "GOAL-04",
                "title": "Resource Library, Reading Lists & Document Attachment",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/mentee/goals/:id/resources",
                "endpoints": "POST /api/v1/goals/:id/resources, GET /api/v1/goals/:id/resources",
                "business_logic": "Provides a curated shared repository of books, whitepapers, GitHub repos, and video tutorials attached directly to the mentorship roadmap.",
                "architecture": "Stored in 'goal_resources' table. URL links scrape OpenGraph metadata (title, preview image, description) asynchronously to render rich visual link cards.",
                "prerequisites": "Active goal roadmap view.",
                "browser_steps": [
                    ("Step 1", "Open Resources Tab", "Click 'Shared Resources' tab inside Goal view."),
                    ("Step 2", "Click Add Resource", "Click '+ Add Resource Link' button."),
                    ("Step 3", "Paste URL", "Enter 'https://kubernetes.io/docs/concepts/architecture/' and type note: 'Key reference for upcoming session'."),
                    ("Step 4", "Save Resource", "Click 'Save Resource'."),
                    ("Step 5", "Inspect Link Card", "Observe rich card renders with Kubernetes logo, title, and direct external link icon.")
                ],
                "expected_ui": "Grid of resource cards with favicon, OpenGraph thumbnail image, title, and mentor recommendation note.",
                "expected_network": "POST /api/v1/goals/:id/resources with {'url': '...', 'notes': '...'} returns HTTP 201 with fetched metadata.",
                "expected_db": "Table 'goal_resources': row inserted with goal_id, url, title, og_image_url, notes.",
                "edge_cases": "Submitting a dead link or non-existent URL gracefully falls back to displaying the raw domain name without crashing."
            },
            {
                "id": "GOAL-05",
                "title": "Skill Competency Progress Radar & Growth Visualization",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/mentee/skills",
                "endpoints": "GET /api/v1/mentee/skills/radar, POST /api/v1/mentee/skills/assess",
                "business_logic": "Visualizes the mentee's skill evolution across multiple technical dimensions (e.g. System Design, Coding, DevOps, Leadership) comparing baseline vs current mastery.",
                "architecture": "Skill assessments scored 1-100 across standard taxonomy. Rendered on client using SVG radar chart. Mentor endorsements increment verified competency scores.",
                "prerequisites": "Mentee account with initial skills self-assessment completed.",
                "browser_steps": [
                    ("Step 1", "Navigate to Skills Radar", "Go to https://stage.getpromentor.com/mentee/skills."),
                    ("Step 2", "Inspect Radar Chart", "Observe 6-axis radar polygon comparing 'Initial Baseline' (light grey) vs 'Current Skill' (indigo)."),
                    ("Step 3", "Update Skill Level", "Click 'Re-assess System Design', move slider from 60 to 75."),
                    ("Step 4", "Save Self-Assessment", "Click 'Update Competency'."),
                    ("Step 5", "Observe Chart Shift", "Verify radar polygon expands outward dynamically.")
                ],
                "expected_ui": "Interactive SVG polygon radar chart with hover tooltips displaying exact score and recent mentor endorsements.",
                "expected_network": "POST /api/v1/mentee/skills/assess with {'skill_id': 'system_design', 'score': 75} returns HTTP 200.",
                "expected_db": "Table 'mentee_skill_scores': score updated, historical assessment row inserted into 'skill_history'.",
                "edge_cases": "Mentor endorsements are marked with a distinct verified badge on the chart axis."
            },
            {
                "id": "GOAL-06",
                "title": "Periodic Progress Review Check-ins & Mentor Notes",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/mentee/goals/:id/notes",
                "endpoints": "POST /api/v1/goals/:id/notes, GET /api/v1/goals/:id/notes",
                "business_logic": "Facilitates structured monthly coaching retro check-ins where mentor and mentee review wins, blockers, and recalibrate milestone timelines.",
                "architecture": "Stored in 'goal_notes' table with privacy visibility settings: 'shared' (visible to both) or 'private_mentor_note' (visible only to mentor).",
                "prerequisites": "Active goal with at least 1 month of tenure.",
                "browser_steps": [
                    ("Step 1", "Open Notes Section", "In Goal view, click 'Check-In Notes' tab."),
                    ("Step 2", "Click New Check-In Note", "Click 'Add Monthly Retro Note'."),
                    ("Step 3", "Select Visibility", "Set visibility toggle to 'Shared with Mentee'."),
                    ("Step 4", "Write Feedback", "Enter notes on progress: 'Alex has shown tremendous growth in microservice decoupling. Next focus is performance benchmarking.'"),
                    ("Step 5", "Save Note", "Click 'Publish Note'.")
                ],
                "expected_ui": "Chronological timeline of notes with author avatar, timestamp, and lock icon for private mentor notes.",
                "expected_network": "POST /api/v1/goals/:id/notes returns HTTP 201 Created.",
                "expected_db": "Table 'goal_notes': row inserted with goal_id, author_id, visibility='shared', content.",
                "edge_cases": "Private mentor notes are filtered out server-side when the requesting user is the mentee."
            },
            {
                "id": "GOAL-07",
                "title": "Mentee Achievement Certificates & Milestone Badges",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/mentee/certificates",
                "endpoints": "GET /api/v1/certificates/:id, POST /api/v1/certificates/generate",
                "business_logic": "Awards tamper-evident digital certificates of completion when a mentee accomplishes 100% of milestones in a major mentorship track, verified by the mentor.",
                "architecture": "Generates PDF certificate with unique cryptographic hash (SHA-256) and public verification URL (/verify/cert/:hash). Mentor signs off with digital signature.",
                "prerequisites": "Goal with all milestones marked completed.",
                "browser_steps": [
                    ("Step 1", "Open Goal Roadmap", "Navigate to 100% completed goal."),
                    ("Step 2", "Inspect Certificate Banner", "Observe celebration banner: 'Track Complete! Certificate Issued'."),
                    ("Step 3", "Click View Certificate", "Click 'View Certificate' button."),
                    ("Step 4", "Inspect Certificate View", "Verify formal border, mentee name, mentor signature, completion date, and QR verification code."),
                    ("Step 5", "Download PDF", "Click 'Download High-Res PDF' button.")
                ],
                "expected_ui": "Formal certificate preview with gold foil seal graphic. Download PDF and 'Add to LinkedIn Profile' buttons.",
                "expected_network": "GET /api/v1/certificates/:id/pdf returns application/pdf stream.",
                "expected_db": "Table 'certificates': row with hash, mentee_id, mentor_id, goal_id, issued_at.",
                "edge_cases": "Anyone scanning the certificate QR code or visiting the verification URL can independently verify authenticity without logging in."
            },
            {
                "id": "GOAL-08",
                "title": "Goal Export, Progress Sharing & Portfolio Showcase",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/mentee/portfolio",
                "endpoints": "GET /api/v1/mentee/portfolio/public, PUT /api/v1/mentee/portfolio/visibility",
                "business_logic": "Enables mentees to showcase their verified mentorship achievements, completed milestones, and mentor recommendations on a public career portfolio link for recruiters.",
                "architecture": "Public read-only portfolio endpoint. Mentee toggles individual goals between public and private. Caches rendered public HTML/JSON with CDN edge caching.",
                "prerequisites": "Mentee with at least 1 completed goal.",
                "browser_steps": [
                    ("Step 1", "Navigate to Portfolio Settings", "Go to Profile Settings -> Public Portfolio."),
                    ("Step 2", "Enable Public Showcase", "Toggle 'Make Portfolio Publicly Accessible' to ON."),
                    ("Step 3", "Select Showcase Items", "Check box next to 'Master Kubernetes & Cloud-Native Architecture'."),
                    ("Step 4", "Copy Share Link", "Click 'Copy Portfolio URL' (e.g. /p/alex-morgan)."),
                    ("Step 5", "Verify Public Incognito View", "Open copied URL in incognito tab and verify polished portfolio displays without authentication.")
                ],
                "expected_ui": "Toggle switch with privacy warning. Public view displays polished resume-style layout with verified ProMentor badges.",
                "expected_network": "PUT /api/v1/mentee/portfolio/visibility returns HTTP 200. Public GET /p/alex-morgan returns rendered page.",
                "expected_db": "Table 'user_profiles': portfolio_public=true. Table 'mentorship_goals': is_public=true.",
                "edge_cases": "Mentees can revoke public access instantly at any time by toggling the switch to OFF."
            }
        ]
    }
    chapters.append(ch9)

    # ─── CHAPTER 10: Multi-Channel Notifications & Activity Feeds (8 features) ───
    ch10 = {
        "id": 10,
        "title": "Multi-Channel Notifications & Activity Feeds",
        "desc": "Real-time in-app notification bell, transactional email alerts, Web Push notifications, Twilio SMS session reminders, preference matrices, and webhook dispatching.",
        "features": [
            {
                "id": "NOTIF-01",
                "title": "Real-Time In-App Notification Center & Bell Icon Badging",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/notifications",
                "endpoints": "GET /api/v1/notifications, WebSocket /ws/notifications",
                "business_logic": "Informs users immediately when sessions are booked, rescheduled, or canceled, when messages arrive, or when milestones are updated, with unread badge counters.",
                "architecture": "Postgres 'notifications' table. WebSocket connection pushes real-time events to frontend. Top navbar bell icon dynamically displays red badge counter of unread items.",
                "prerequisites": "Logged-in user with active browser session.",
                "browser_steps": [
                    ("Step 1", "Inspect Notification Bell", "Look at bell icon in top right navbar; note unread badge counter (e.g. '3')."),
                    ("Step 2", "Click Notification Bell", "Click bell icon to open notification dropdown popover."),
                    ("Step 3", "Review Recent Notifications", "Observe notifications: 'Session Confirmed with Dr. Elena', 'New Message received'."),
                    ("Step 4", "Click Notification Item", "Click a session notification. Verify popover closes and browser navigates to that session detail page."),
                    ("Step 5", "Verify Unread Counter", "Verify badge counter decrements from 3 to 2.")
                ],
                "expected_ui": "Dropdown menu with categorized icons (calendar for sessions, chat bubble for messages, star for reviews). Click-to-read animation.",
                "expected_network": "WebSocket event notification_received received. PATCH /api/v1/notifications/:id/read returns HTTP 200.",
                "expected_db": "Table 'notifications': read_at timestamp updated from NULL to NOW().",
                "edge_cases": "Receiving a notification while dropdown is open dynamically prepends the new item to the top without disturbing open state."
            },
            {
                "id": "NOTIF-02",
                "title": "Transactional Email Notifications with Unsubscribe Routing",
                "role": "All Users",
                "url": "https://stage.getpromentor.com/settings/notifications",
                "endpoints": "Outbox worker, SMTP integration (Mailpit/SendGrid)",
                "business_logic": "Dispatches critical operational emails (booking confirmations, receipt PDFs, password resets) with responsive HTML formatting and RFC 8058 one-click unsubscribe headers.",
                "architecture": "Events written to 'outbox_events' table in same database transaction as business action. Outbox poller renders HTML templates with Go template engine and sends via SMTP/API.",
                "prerequisites": "Staging transactional email catcher active at https://mail-stage.getpromentor.com.",
                "browser_steps": [
                    ("Step 1", "Trigger Action", "Book a session or request password reset."),
                    ("Step 2", "Open Mailcatcher Web UI", "Open https://mail-stage.getpromentor.com in a separate tab."),
                    ("Step 3", "Locate Email", "Find new email with subject 'Booking Confirmed: Session with Dr. Elena Rostova'."),
                    ("Step 4", "Inspect Email Rendering", "Verify email displays ProMentor header, session date/time, join link button, and .ics calendar attachment."),
                    ("Step 5", "Inspect Unsubscribe Link", "Verify bottom footer contains valid unsubscribe URL and List-Unsubscribe header.")
                ],
                "expected_ui": "Crisp HTML email with inline CSS, accessible dark/light mode styles, and bulletproof CTA buttons.",
                "expected_network": "SMTP transmission on port 1025. Outbox record status transitions from 'pending' to 'sent'.",
                "expected_db": "Table 'outbox_events': status='sent', sent_at=NOW(). Table 'email_logs': recipient, template_name, message_id.",
                "edge_cases": "If SMTP server experiences transient outage, outbox worker retries with exponential backoff up to 5 attempts."
            },
            {
                "id": "NOTIF-03",
                "title": "Web Push Notifications via Service Workers",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/settings/notifications",
                "endpoints": "POST /api/v1/notifications/push/subscribe",
                "business_logic": "Delivers desktop and mobile OS notifications even when the ProMentor browser tab is closed, alerting users 10 minutes prior to call start times.",
                "architecture": "Implements W3C Push API and VAPID protocol. Browser registers service worker, requests PushManager subscription, and posts public key and endpoint to backend.",
                "prerequisites": "Browser supporting Service Workers and Push API (Chrome, Edge, Firefox).",
                "browser_steps": [
                    ("Step 1", "Open Notification Settings", "Go to Profile Settings -> Notifications tab."),
                    ("Step 2", "Enable Desktop Push", "Toggle 'Desktop Push Notifications' switch to ON."),
                    ("Step 3", "Accept Browser Permission", "Click 'Allow' on native browser prompt: 'stage.getpromentor.com wants to send you notifications'."),
                    ("Step 4", "Send Test Push", "Click 'Send Test Notification' button."),
                    ("Step 5", "Verify System Notification", "Observe native OS desktop banner notification appear in top right of screen with sound.")
                ],
                "expected_ui": "Toggle switch smoothly activates. Native OS notification appears with ProMentor icon and 'Test Notification: Push alerts active!' text.",
                "expected_network": "POST /api/v1/notifications/push/subscribe with {'endpoint': 'https://fcm.googleapis.com/...', 'keys': {...}} returns HTTP 201.",
                "expected_db": "Table 'user_push_subscriptions': row inserted with user_id, endpoint, p256dh_key, auth_key.",
                "edge_cases": "If user denies native browser permission, toggle switch reverts to OFF with helpful instructions on how to reset site permissions in browser settings."
            },
            {
                "id": "NOTIF-04",
                "title": "SMS Reminders for Upcoming Sessions (Twilio Integration)",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/settings/notifications",
                "endpoints": "POST /api/v1/notifications/phone/verify, Twilio SMS API",
                "business_logic": "Sends urgent SMS text messages (e.g. 'Your mentorship session with Dr. Elena begins in 15 minutes: https://stage.getpromentor.com/s/123') to minimize no-shows.",
                "architecture": "Integrates Twilio Programmable SMS. Mentee verifies mobile number via 6-digit SMS OTP. Scheduled cron checks sessions starting in 15 minutes and dispatches SMS.",
                "prerequisites": "Account with verified mobile phone number.",
                "browser_steps": [
                    ("Step 1", "Add Mobile Number", "Go to Settings -> Notifications -> SMS Alerts."),
                    ("Step 2", "Enter Phone Number", "Type mobile number '+1 555 019 2834' and click 'Verify Phone'."),
                    ("Step 3", "Enter SMS Code", "Type 6-digit code received via SMS."),
                    ("Step 4", "Enable 15-Minute Reminder", "Check 'Send SMS reminder 15 minutes before video sessions'."),
                    ("Step 5", "Save Preference", "Click 'Save Preferences'.")
                ],
                "expected_ui": "International phone input with country flag selector. OTP verification input modal.",
                "expected_network": "POST /api/v1/notifications/phone/verify with {'code': '123456'} returns HTTP 200.",
                "expected_db": "Table 'users': phone_number, phone_verified=true. Table 'user_notification_preferences': sms_session_reminders=true.",
                "edge_cases": "Users can reply 'STOP' at any time to automatically opt out via Twilio webhook integration."
            },
            {
                "id": "NOTIF-05",
                "title": "Granular User Notification Preference Matrix",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/settings/notifications",
                "endpoints": "GET /api/v1/users/me/notification-preferences, PUT /api/v1/users/me/notification-preferences",
                "business_logic": "Gives users complete autonomy over communication channels by providing a matrix to independently toggle Email, In-App, Push, and SMS across 6 event categories.",
                "architecture": "Stored in 'notification_preferences' table as boolean flags keyed by user_id and category (sessions, messages, reviews, goals, marketing, system).",
                "prerequisites": "Logged-in user in notification settings view.",
                "browser_steps": [
                    ("Step 1", "Open Preference Matrix", "Go to Settings -> Notification Preferences."),
                    ("Step 2", "Inspect Matrix Grid", "Observe 2D table: Rows (Session Updates, Messages, Goal Milestones, Marketing) x Columns (Email, In-App, Push, SMS)."),
                    ("Step 3", "Turn Off Marketing Emails", "Uncheck 'Email' for Marketing & Newsletter row."),
                    ("Step 4", "Enable SMS for Sessions", "Check 'SMS' for Session Reminders."),
                    ("Step 5", "Save Matrix", "Click 'Save Preferences' button.")
                ],
                "expected_ui": "Clean interactive matrix table with toggle checkboxes. Toast notification: 'Notification preferences updated'.",
                "expected_network": "PUT /api/v1/users/me/notification-preferences returns HTTP 200 with updated JSON preference object.",
                "expected_db": "Table 'notification_preferences': updated row with specific channel boolean flags.",
                "edge_cases": "Critical security alerts (e.g. Password Changed, New Device Login) are mandatory and cannot be disabled in the matrix."
            },
            {
                "id": "NOTIF-06",
                "title": "Daily & Weekly Digest Email Summaries",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/settings/notifications",
                "endpoints": "Cron worker, GET /api/v1/digests/preview",
                "business_logic": "Reduces notification inbox clutter by bundling non-urgent notifications (unread messages, new reviews, upcoming week schedule) into a single weekly digest email sent on Monday mornings.",
                "architecture": "Cron evaluates users with digest_frequency='weekly'. Aggregates events from 'activity_feed' table over past 7 days. Compiles email using digest template and dispatches.",
                "prerequisites": "User with weekly digest enabled.",
                "browser_steps": [
                    ("Step 1", "Configure Digest Frequency", "In Notification Settings, find 'Email Cadence'."),
                    ("Step 2", "Select Weekly Digest", "Select radio button 'Weekly Summary Digest (Mondays at 8:00 AM)'."),
                    ("Step 3", "Preview Sample Digest", "Click 'Preview Digest' button."),
                    ("Step 4", "Inspect Preview Modal", "Modal displays rendered digest showing: 'Upcoming Sessions (2)', 'Tasks Due this Week (3)', 'Recommended Mentors (3)'.")
                ],
                "expected_ui": "Radio options: 'Instant (As it happens)', 'Daily Digest', 'Weekly Digest'. Clean modal preview.",
                "expected_network": "GET /api/v1/digests/preview returns HTTP 200 with rendered HTML preview.",
                "expected_db": "Table 'notification_preferences': email_digest_cadence='weekly'.",
                "edge_cases": "If a user has zero activity or scheduled sessions during the week, the digest email is suppressed to avoid spam."
            },
            {
                "id": "NOTIF-07",
                "title": "Notification Grouping, Mark as Read & Clearing",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/notifications",
                "endpoints": "POST /api/v1/notifications/mark-all-read, DELETE /api/v1/notifications/clear",
                "business_logic": "Prevents notification fatigue by intelligently grouping multiple rapid events (e.g. 'Alex sent 4 messages') and providing 1-click 'Mark All as Read' and 'Clear All'.",
                "architecture": "Query groups unread messages from same channel within 1-hour window into a single composite notification row. Batch UPDATE queries set read_at=NOW() for all user notifications.",
                "prerequisites": "Notification center with at least 5 unread items.",
                "browser_steps": [
                    ("Step 1", "Open Notifications Center", "Navigate to https://stage.getpromentor.com/notifications full-page view."),
                    ("Step 2", "Inspect Grouped Item", "Observe single notification: 'Elena Rostova sent 3 new messages' instead of 3 separate lines."),
                    ("Step 3", "Click Mark All Read", "Click 'Mark All as Read' button in top toolbar."),
                    ("Step 4", "Verify Visual Feedback", "Observe all unread highlight bars fade out. Navbar badge disappears."),
                    ("Step 5", "Filter by Unread", "Click 'Unread' tab filter. Empty state graphic displays: 'You are all caught up!'")
                ],
                "expected_ui": "Full-page feed with tabs (All, Unread, Mentorship, Financial). Clean empty state illustration.",
                "expected_network": "POST /api/v1/notifications/mark-all-read returns HTTP 200 with {'marked_count': 5}.",
                "expected_db": "Table 'notifications': UPDATE notifications SET read_at = NOW() WHERE user_id = $1 AND read_at IS NULL.",
                "edge_cases": "Clearing notifications performs a soft-delete (is_archived=true), preserving historical audit records."
            },
            {
                "id": "NOTIF-08",
                "title": "Webhook Event Dispatcher for Third-Party Integrations",
                "role": "Enterprise / Mentor",
                "url": "https://stage.getpromentor.com/settings/webhooks",
                "endpoints": "POST /api/v1/webhooks/endpoints, GET /api/v1/webhooks/logs",
                "business_logic": "Enables corporate partners and power mentors to stream real-time platform events (session.created, session.completed, payment.settled) to external Slack bots or custom CRM systems.",
                "architecture": "Webhook dispatcher sends HTTP POST with JSON payload. Signs request with HMAC-SHA256 signature header (X-ProMentor-Signature). Retries failed deliveries (5xx/timeouts) with exponential backoff.",
                "prerequisites": "User with developer/enterprise features enabled and a test webhook URL (e.g. webhook.site).",
                "browser_steps": [
                    ("Step 1", "Open Webhooks Portal", "Navigate to Settings -> Webhooks."),
                    ("Step 2", "Click Add Endpoint", "Click '+ Add Webhook Endpoint' button."),
                    ("Step 3", "Enter Endpoint URL", "Paste destination URL 'https://webhook.site/my-endpoint'."),
                    ("Step 4", "Select Subscribed Events", "Check 'session.completed' and 'review.created'."),
                    ("Step 5", "Save & Copy Secret", "Click 'Create Webhook' and copy the generated signing secret 'whsec_...'."),
                    ("Step 6", "Send Ping Event", "Click 'Send Test Ping' and verify HTTP 200 response log in the delivery log table.")
                ],
                "expected_ui": "Webhook dashboard showing endpoint URL, active status toggle, signing secret reveal button, and recent delivery log table with HTTP response codes.",
                "expected_network": "POST /api/v1/webhooks/endpoints returns HTTP 201. POST to external webhook URL carries X-ProMentor-Signature header.",
                "expected_db": "Table 'webhook_endpoints': row inserted with url, secret, subscribed_events. Table 'webhook_deliveries': logs payload, response_status=200.",
                "edge_cases": "If an external endpoint repeatedly returns 500 errors for 24 hours, the endpoint is auto-disabled to prevent infinite queue buildup."
            }
        ]
    }
    chapters.append(ch10)

    print("Chapters 7 to 10 built successfully.")
    return chapters

if __name__ == "__main__":
    chs = get_chapters_7_to_10()
    print(f"Chapters 7 to 10 count: {len(chs)}")
    total_f = sum(len(c['features']) for c in chs)
    print(f"Features count in part 2: {total_f}")
