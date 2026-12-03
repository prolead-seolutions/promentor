# ProMentor Specification Manual - Features Data Part 1 (Chapters 1 to 7)

def get_chapters_1_to_7():
    return [
        {
            "id": 1,
            "title": "Identity, Authentication & Security Governance",
            "desc": "User identity lifecycle, multi-role registration, dual JWT token rotation, WebAuthn passkeys, TOTP 2FA, session management, and GDPR compliance.",
            "features": [
                {
                    "id": "AUTH-01",
                    "title": "Multi-Role User Registration & Verification",
                    "role": "Anonymous Visitor",
                    "url": "https://stage.getpromentor.com/signup",
                    "endpoints": "POST /api/v1/auth/register, POST /api/v1/auth/verify-email",
                    "business_logic": "Enables new individual users to register as either a mentee seeking career acceleration or a verified mentor offering coaching. It enforces unique email identities, collects initial persona information, and enforces mandatory cryptographic email verification before activating full platform privileges.",
                    "architecture": "The user entity is created in PostgreSQL with email_verified=false and status='pending'. The system generates a cryptographically secure random token signed with HMAC-SHA256, stores its salted hash in email_verification_tokens with a 24-hour TTL, and publishes a UserRegisteredEvent to the outbox table for transactional email dispatch. Password hashing uses Bcrypt with cost factor 12.",
                    "prerequisites": "Fresh browser incognito session. Staging database running with clean test state or unique test email address.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Signup Page", "Open browser and go to https://stage.getpromentor.com/signup. Verify landing form renders cleanly."),
                        ("Step 2", "Select User Role", "Click the 'Mentee' or 'Mentor' persona tab to define primary account capabilities."),
                        ("Step 3", "Fill Credentials", "Enter Full Name 'Alex Morgan', valid email 'alex.morgan.test@example.com', and password 'SecurePass123!'."),
                        ("Step 4", "Accept Terms", "Check the 'I agree to the Terms of Service and Privacy Policy' checkbox."),
                        ("Step 5", "Submit Registration", "Click the 'Create Account' button and observe button state transitions to loading."),
                        ("Step 6", "Verify Redirect", "Observe navigation to '/verify-email-pending' with instructions and resend countdown."),
                        ("Step 7", "Complete Verification", "Click verification link from email or input 6-digit confirmation code on screen.")
                    ],
                    "expected_ui": "The form displays real-time password strength validation indicators. Upon submission, an inline spinner appears, followed by a green toast notification: 'Account created! Verification link sent to your email.' The page redirects to the verification holding view with an active 60-second resend cooldown timer.",
                    "expected_network": "POST /api/v1/auth/register returns HTTP 201 Created with JSON payload: {'status': 'success', 'data': {'user_id': 'uuid-v4', 'email': 'alex.morgan.test@example.com', 'email_verified': false}}. Request carries X-Correlation-ID header.",
                    "expected_db": "Table 'users' receives a row with email, password_hash ($2a$12$...), role='mentee', email_verified=false. Table 'email_verification_tokens' contains token hash with expires_at = NOW() + 24 hours. Table 'audit_logs' records action='user_register'.",
                    "edge_cases": "Duplicate email returns HTTP 409 Conflict with inline error 'Email is already registered'. Weak password (<8 chars or no numbers) triggers client-side validation prevention and HTTP 422 Unprocessable Entity. Rate limiting triggers HTTP 429 after 5 attempts per minute."
                },
                {
                    "id": "AUTH-02",
                    "title": "Password-Based Authentication & Dual JWT Issuance",
                    "role": "Registered User",
                    "url": "https://stage.getpromentor.com/login",
                    "endpoints": "POST /api/v1/auth/login",
                    "business_logic": "Authenticates returning users securely via email and password credentials, returning short-lived access tokens for low-latency stateless authorization and long-lived refresh tokens stored securely for session continuity.",
                    "architecture": "Validates credentials against users table via Bcrypt comparison. Upon successful authentication, generates a signed RS256/HS256 JWT access token (15-minute expiration) carrying user_id, role, and permissions claims. Generates a cryptographically random refresh token (7-day expiration) stored in user_sessions table with device fingerprint and IP hash.",
                    "prerequisites": "Pre-registered, verified user account with email 'alex.morgan.test@example.com' and password 'SecurePass123!'.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Login", "Navigate to https://stage.getpromentor.com/login."),
                        ("Step 2", "Enter Email", "Type 'alex.morgan.test@example.com' into the Email input field."),
                        ("Step 3", "Enter Password", "Type 'SecurePass123!' into the Password field. Toggle eye icon to verify input masking."),
                        ("Step 4", "Remember Me Option", "Select 'Remember this device for 30 days' checkbox."),
                        ("Step 5", "Submit Login", "Click 'Sign In' button or press Enter key."),
                        ("Step 6", "Verify Dashboard", "Observe redirection to persona dashboard (/mentee/dashboard or /mentor/dashboard).")
                    ],
                    "expected_ui": "Submit button displays animated loading state. Upon success, toast confirms 'Welcome back, Alex!'. Top navigation bar updates immediately to display user avatar, notification bell icon, and role-appropriate navigation tabs.",
                    "expected_network": "POST /api/v1/auth/login returns HTTP 200 OK with payload: {'status': 'success', 'data': {'access_token': 'eyJhbGciOi...', 'refresh_token': 'rt_...', 'expires_in': 900, 'user': {'id': '...', 'email': '...', 'role': 'mentee'}}}.",
                    "expected_db": "Table 'user_sessions' receives an active session record with token_hash, last_active_at=NOW(), ip_address, and user_agent. Table 'users' updates last_login_at timestamp.",
                    "edge_cases": "Incorrect password returns HTTP 401 Unauthorized with generic message 'Invalid email or password' to prevent user enumeration. 5 failed consecutive attempts trigger account temporary lockout for 15 minutes."
                },
                {
                    "id": "AUTH-03",
                    "title": "Sliding Session & Cryptographic Token Rotation",
                    "role": "Authenticated User",
                    "url": "https://stage.getpromentor.com/mentee/dashboard",
                    "endpoints": "POST /api/v1/auth/refresh",
                    "business_logic": "Maintains seamless user sessions without requiring repeated manual logins while preventing token theft or reuse through strict single-use refresh token rotation.",
                    "architecture": "When the frontend receives an HTTP 401 Unauthorized on an API request or detects access token expiry (<60 seconds remaining), an HTTP interceptor queues outgoing requests and calls /api/v1/auth/refresh. The server verifies the refresh token, revokes it immediately, issues a new access/refresh token pair, and commits the transaction atomically. Replay of an already-used refresh token revokes all descendant sessions immediately as a security breach.",
                    "prerequisites": "Active session with valid refresh token stored in browser localStorage / secure cookie.",
                    "browser_steps": [
                        ("Step 1", "Open DevTools", "Open Chrome DevTools -> Application -> Local Storage. Verify access_token and refresh_token exist."),
                        ("Step 2", "Simulate Token Expiry", "Manually edit or expire access_token in Local Storage or wait 15 minutes."),
                        ("Step 3", "Trigger Protected Call", "Navigate to /mentee/sessions or click any authenticated navigation tab."),
                        ("Step 4", "Inspect Network Tab", "Filter Network tab by 'refresh'. Observe silent background POST /api/v1/auth/refresh call."),
                        ("Step 5", "Verify Request Replay", "Observe that original protected API call (/sessions/my) automatically retries and succeeds without page reload.")
                    ],
                    "expected_ui": "The user experiences zero interruption or modal prompts. Data loads seamlessly as the interceptor transparently negotiates fresh credentials.",
                    "expected_network": "POST /api/v1/auth/refresh with body {'refresh_token': 'rt_old'} returns HTTP 200 OK with new {'access_token': '...', 'refresh_token': 'rt_new'}. Subsequent API call completes with HTTP 200.",
                    "expected_db": "Table 'user_sessions': Previous refresh token status updated to revoked=true, replaced_by='rt_new_hash'. New session row inserted with active=true.",
                    "edge_cases": "Submitting a previously revoked refresh token returns HTTP 401 and triggers an automated security alert revoking all active sessions for that user_id."
                },
                {
                    "id": "AUTH-04",
                    "title": "OAuth 2.0 Single Sign-On (Google & GitHub)",
                    "role": "All Users",
                    "url": "https://stage.getpromentor.com/login",
                    "endpoints": "POST /api/v1/auth/oauth/exchange",
                    "business_logic": "Provides frictionless one-click social authentication via trusted third-party identity providers (Google and GitHub), eliminating password friction while ensuring verified email authenticity.",
                    "architecture": "Frontend initiates OAuth redirect with client_id, redirect_uri, scope, and cryptographically random state parameter stored in sessionStorage. Identity provider redirects back with code and state. Frontend verifies state parameter to prevent CSRF, then posts the authorization code to /api/v1/auth/oauth/exchange. Backend performs server-to-server token exchange, retrieves verified user profile, provisions or links the account, and issues platform JWTs.",
                    "prerequisites": "Valid Google or GitHub test account credentials. OAuth credentials configured in backend .env.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Login", "Go to https://stage.getpromentor.com/login."),
                        ("Step 2", "Click Social Auth Button", "Click 'Continue with Google' or 'Continue with GitHub' button."),
                        ("Step 3", "Authenticate with IdP", "On provider consent screen, authorize ProMentor application permissions."),
                        ("Step 4", "Observe Callback", "Browser redirects back to /auth/callback?code=...&state=..."),
                        ("Step 5", "Complete Handshake", "Observe automatic redirect into authenticated application dashboard.")
                    ],
                    "expected_ui": "Smooth transition from login screen to third-party provider and instant return to ProMentor with authenticated user state active in top header.",
                    "expected_network": "POST /api/v1/auth/oauth/exchange with {'provider': 'google', 'code': '4/0A...', 'redirect_uri': '...'} returns HTTP 200 with JWT session tokens and user payload.",
                    "expected_db": "Table 'users' receives new row if first login (with oauth_provider='google', oauth_id='...', email_verified=true) or updates existing user record. Table 'user_profiles' created automatically.",
                    "edge_cases": "Mismatched state parameter displays error: 'Security validation failed (CSRF state mismatch)'. Denied OAuth consent redirects to /login with notification: 'Social login cancelled'."
                },
                {
                    "id": "AUTH-05",
                    "title": "Multi-Factor Authentication (TOTP Authenticator)",
                    "role": "Authenticated User",
                    "url": "https://stage.getpromentor.com/mentee/profile/security",
                    "endpoints": "POST /api/v1/users/mfa/setup, POST /api/v1/users/mfa/verify",
                    "business_logic": "Adds a critical second layer of defense for user accounts, requiring a time-based one-time passcode generated by standard authenticator apps (Google Authenticator, 1Password, Authy) on sensitive logins.",
                    "architecture": "Backend generates a secure base32 secret key, stores it encrypted in user_mfa table with confirmed=false, and outputs a otpauth:// URI and QR code image. User scans QR code and submits a 6-digit code. Server validates code using TOTP RFC 6238 algorithm (with 1-step window tolerance for clock drift). Upon successful verification, sets confirmed=true and generates 8 single-use alphanumeric emergency backup codes hashed via SHA-256.",
                    "prerequisites": "Logged-in user. Mobile authenticator application or browser TOTP extension available.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Security Settings", "Go to Profile -> Settings -> Security tab."),
                        ("Step 2", "Initiate MFA Setup", "Click 'Enable Two-Factor Authentication' button."),
                        ("Step 3", "Scan QR Code", "Scan the rendered QR code with Authenticator app, or copy manual secret key."),
                        ("Step 4", "Enter Verification Code", "Type current 6-digit rotating code into confirmation input."),
                        ("Step 5", "Confirm Setup", "Click 'Verify & Enable MFA' button."),
                        ("Step 6", "Download Backup Codes", "Download or print the 8 emergency backup codes displayed in the modal.")
                    ],
                    "expected_ui": "QR code renders sharply in modal with copyable manual text key. Upon verification, modal displays emergency backup codes with 'Copy All' and 'Download' buttons, and security page shows '2FA Status: Enabled (Active)'.",
                    "expected_network": "POST /api/v1/users/mfa/setup returns HTTP 200 with secret and qr_code_url. POST /api/v1/users/mfa/verify returns HTTP 200 with {'success': true, 'backup_codes': [...]}.",
                    "expected_db": "Table 'users': mfa_enabled=true. Table 'user_mfa': secret_encrypted, confirmed=true. Table 'user_backup_codes': 8 rows with hashed codes and used=false.",
                    "edge_cases": "Submitting expired or incorrect 6-digit code returns HTTP 400 with 'Invalid verification code. Please check your device clock and try again.' Backup code can only be used once."
                },
                {
                    "id": "AUTH-06",
                    "title": "WebAuthn / FIDO2 Biometric Hardware Passkeys",
                    "role": "Authenticated User",
                    "url": "https://stage.getpromentor.com/mentee/profile/security",
                    "endpoints": "POST /api/v1/webauthn/register/begin, POST /api/v1/webauthn/register/finish",
                    "business_logic": "Enables state-of-the-art passwordless authentication leveraging platform biometrics (Touch ID, Face ID, Windows Hello) and hardware security keys (YubiKey), eliminating credential theft and phishing attacks.",
                    "architecture": "Implements W3C WebAuthn Level 3 specification. Client calls /register/begin to receive cryptographic challenge and RP entity settings. Navigator.credentials.create() invokes native browser authenticator. Client signs challenge with private key and sends attestation object and credential ID to /register/finish. Server verifies signature, validates origin and RP ID, and stores credential public key.",
                    "prerequisites": "Modern browser supporting WebAuthn API (Chrome, Edge, Safari). Hardware biometric sensor or security key enabled on device.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Passkeys", "Go to Profile Settings -> Security -> Passkeys section."),
                        ("Step 2", "Register New Passkey", "Click 'Add Passkey / Security Key' button."),
                        ("Step 3", "Assign Label", "Type friendly name (e.g. 'MacBook Pro Touch ID') in dialog."),
                        ("Step 4", "Trigger Biometric Prompt", "Click 'Continue' and complete OS biometric prompt (Touch ID / Windows Hello)."),
                        ("Step 5", "Verify Registration", "Verify new passkey appears in registered keys list with date and device icon.")
                    ],
                    "expected_ui": "Native browser WebAuthn modal appears asking for biometric or security key touch. Upon success, table updates with new key name, creation timestamp, and 'Delete' button.",
                    "expected_network": "POST /api/v1/webauthn/register/begin returns challenge options. POST /api/v1/webauthn/register/finish returns HTTP 201 Created with {'credential_id': '...', 'status': 'active'}.",
                    "expected_db": "Table 'webauthn_credentials': row created with user_id, credential_id, public_key, sign_count=0, aaguid, and friendly_name.",
                    "edge_cases": "User cancelling browser biometric prompt gracefully cancels request without crash, displaying warning toast: 'Passkey registration cancelled by user'."
                },
                {
                    "id": "AUTH-07",
                    "title": "Self-Service Password Reset & Recovery Workflow",
                    "role": "Unauthenticated User",
                    "url": "https://stage.getpromentor.com/forgot-password",
                    "endpoints": "POST /api/v1/auth/forgot-password, POST /api/v1/auth/reset-password",
                    "business_logic": "Provides a secure, self-service pathway for users locked out of their accounts to regain access without administrator intervention while mitigating account takeover risks.",
                    "architecture": "User enters email on /forgot-password. Server looks up user; regardless of whether user exists, returns identical success message to prevent user enumeration. If user exists, generates high-entropy random token with 60-minute expiration, hashes it with SHA-256 before storing in password_resets table, and dispatches reset link via email. Submitting new password invalidates all existing sessions.",
                    "prerequisites": "Pre-existing user account. Access to email inbox.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Forgot Password", "Click 'Forgot Password?' link on /login or navigate to https://stage.getpromentor.com/forgot-password."),
                        ("Step 2", "Submit Registered Email", "Enter registered email address and click 'Send Password Reset Link'."),
                        ("Step 3", "Check Inbox", "Open email catcher and locate 'Reset Your ProMentor Password' message."),
                        ("Step 4", "Click Reset Link", "Click link formatted as /reset-password?token=... to open password reset form."),
                        ("Step 5", "Enter New Password", "Type new strong password and confirm password."),
                        ("Step 6", "Submit New Password", "Click 'Update Password' button and verify redirect to /login.")
                    ],
                    "expected_ui": "Forgot password form displays clear confirmation message: 'If an account exists for this email, a reset link has been dispatched.' Reset form enforces matching passwords with live validation indicators.",
                    "expected_network": "POST /api/v1/auth/forgot-password returns HTTP 200. POST /api/v1/auth/reset-password with {'token': '...', 'new_password': '...'} returns HTTP 200 with {'message': 'Password reset successful'}.",
                    "expected_db": "Table 'users': password_hash updated to new Bcrypt hash, token_version incremented. Table 'password_resets': used=true, consumed_at=NOW(). Table 'user_sessions': all active sessions marked revoked=true.",
                    "edge_cases": "Expired token (>60 mins) displays alert: 'Password reset link has expired. Please request a new one.' Reusing a previously consumed token displays error: 'This reset token has already been used.'"
                },
                {
                    "id": "AUTH-08",
                    "title": "In-App Password Modification & Global Session Revocation",
                    "role": "Authenticated User",
                    "url": "https://stage.getpromentor.com/mentee/profile/security",
                    "endpoints": "POST /api/v1/users/change-password",
                    "business_logic": "Allows authenticated users to change their account password securely while providing an option to terminate all other active login sessions across all devices.",
                    "architecture": "Verifies current password against database Bcrypt hash. Enforces that new password does not match current password and meets complexity requirements. Updates password_hash, increments token_version, and if 'Sign out of other devices' is checked, revokes all sessions in user_sessions table except current session ID.",
                    "prerequisites": "Logged-in user with active session.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Security Settings", "Go to Profile -> Settings -> Security tab."),
                        ("Step 2", "Locate Password Section", "Find 'Change Password' form."),
                        ("Step 3", "Input Current Password", "Type existing valid password in 'Current Password' field."),
                        ("Step 4", "Input New Password", "Type new strong password in 'New Password' and 'Confirm New Password'."),
                        ("Step 5", "Select Global Logout", "Check 'Log out of all other devices and active sessions'."),
                        ("Step 6", "Submit Change", "Click 'Save Changes' button.")
                    ],
                    "expected_ui": "Green confirmation toast: 'Password updated successfully. Other device sessions have been terminated.' Password form inputs clear automatically.",
                    "expected_network": "POST /api/v1/users/change-password with {'current_password': '...', 'new_password': '...', 'revoke_others': true} returns HTTP 200 OK.",
                    "expected_db": "Table 'users': password_hash updated, updated_at=NOW(). Table 'user_sessions': all rows with user_id matching except current session marked revoked=true.",
                    "edge_cases": "Entering incorrect current password returns HTTP 400 with 'Current password does not match'. New password identical to current returns HTTP 422 with 'New password cannot be the same as old password'."
                },
                {
                    "id": "AUTH-09",
                    "title": "Comprehensive User Profile Customization",
                    "role": "Authenticated User",
                    "url": "https://stage.getpromentor.com/mentee/profile/edit",
                    "endpoints": "GET /api/v1/users/me/profile, PUT /api/v1/users/me/profile",
                    "business_logic": "Enables users to manage their public professional identity, including professional headline, comprehensive bio, expertise tags, years of industry experience, LinkedIn/GitHub links, and mentor hourly rates.",
                    "architecture": "Profile data resides in user_profiles table with a 1-to-1 foreign key to users. Input text is sanitized against XSS using bleach/sanitize libraries. Skills tags are normalized to lowercase trimmed arrays. Updates invalidate cached public mentor profile records in Redis key cache:mentor:profile:{id}.",
                    "prerequisites": "Authenticated user navigating their profile.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Edit Profile", "Click User Avatar -> 'Edit Profile' or go to /mentee/profile/edit."),
                        ("Step 2", "Edit Headline", "Update Headline to 'Staff Distributed Systems Engineer @ TechCorp'."),
                        ("Step 3", "Edit Bio", "Type rich bio describing technical mentorship specialties in Bio textarea."),
                        ("Step 4", "Add Skill Badges", "Type 'Kubernetes', press Enter; type 'Go', press Enter to add skill tags."),
                        ("Step 5", "Update Social Links", "Enter LinkedIn profile URL and GitHub username."),
                        ("Step 6", "Set Hourly Rate (Mentor)", "If mentor, update hourly rate from $120 to $150/hr."),
                        ("Step 7", "Save Profile", "Click 'Save Changes' button at bottom of page.")
                    ],
                    "expected_ui": "Real-time character counters update beneath Bio (max 2000 chars). Skill tags render as removable colored badges. Upon clicking Save, button shows loading spinner, followed by toast: 'Profile updated successfully'.",
                    "expected_network": "PUT /api/v1/users/me/profile returns HTTP 200 with updated profile object: {'headline': 'Staff Distributed Systems Engineer...', 'skills': ['kubernetes', 'go'], ...}.",
                    "expected_db": "Table 'user_profiles': headline, bio, skills, hourly_rate_cents updated. Redis cache key cache:mentor:profile:{id} evicted.",
                    "edge_cases": "Entering bio exceeding 2000 characters triggers client validation block. Submitting invalid social URL format (missing https://) shows inline validation error."
                },
                {
                    "id": "AUTH-10",
                    "title": "Profile Avatar Upload, Magic Byte Sniffing & Sanitization",
                    "role": "Authenticated User",
                    "url": "https://stage.getpromentor.com/mentee/profile/edit",
                    "endpoints": "PATCH /api/v1/users/me/avatar",
                    "business_logic": "Allows users to upload custom avatar images with strict security screening preventing malicious executable uploads, image bomb DOS attacks, and cross-site scripting vectors.",
                    "architecture": "Multipart form upload handled by backend sanitizer. Validates file size (max 5MB), inspects first 512 bytes for magic number MIME verification (image/jpeg, image/png, image/webp only; rejecting disguised EXEs/PHP scripts). Strips EXIF metadata to protect user privacy. Generates unique UUID filename, resizes image to standard 400x400 square, stores in local/S3 bucket, and updates avatar_url in users table.",
                    "prerequisites": "Authenticated user with test image file (PNG/JPEG under 5MB).",
                    "browser_steps": [
                        ("Step 1", "Navigate to Profile", "Open Profile Edit page."),
                        ("Step 2", "Click Avatar Overlay", "Hover over existing avatar image and click the camera/upload icon."),
                        ("Step 3", "Select Image File", "Choose 'avatar.png' (valid PNG image) from local file browser dialog."),
                        ("Step 4", "Crop Image", "Adjust square cropping box modal to center portrait."),
                        ("Step 5", "Confirm Upload", "Click 'Apply & Save' button."),
                        ("Step 6", "Verify Update", "Observe instant update of avatar across top navbar and profile preview.")
                    ],
                    "expected_ui": "Cropping dialog opens with preview slider. Progress bar indicates upload percentage. Upon completion, avatar refreshes immediately with smooth fade-in.",
                    "expected_network": "PATCH /api/v1/users/me/avatar (multipart/form-data) returns HTTP 200 OK with payload {'avatar_url': '/uploads/avatar_uuid.webp'}.",
                    "expected_db": "Table 'users': avatar_url updated to new URL path. Old avatar file queued for background garbage collection.",
                    "edge_cases": "Uploading .exe disguised as .jpg fails magic byte verification with HTTP 400 'Invalid file format. Only real JPEG, PNG, and WebP images are permitted.' Files >5MB rejected with HTTP 413 Payload Too Large."
                },
                {
                    "id": "AUTH-11",
                    "title": "Account Deactivation, Deletion & GDPR Data Archive Export",
                    "role": "Authenticated User",
                    "url": "https://stage.getpromentor.com/mentee/profile/privacy",
                    "endpoints": "POST /api/v1/users/export-data, DELETE /api/v1/users/me",
                    "business_logic": "Complies with GDPR and CCPA privacy standards, allowing users to download an exhaustive machine-readable JSON archive of all personal data or permanently anonymize/delete their account.",
                    "architecture": "Data export aggregates profile, sessions history, payments receipts, review comments, and messages into a structured ZIP archive with SHA-256 integrity checksum. Account deletion marks user as deleted_at=NOW(), scrubs email to anonymized hash, purges PII, preserves immutable financial ledger entries for tax compliance, and terminates all active sessions.",
                    "prerequisites": "Authenticated user with existing session and historical platform interactions.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Privacy", "Go to Settings -> Privacy & Data Rights tab."),
                        ("Step 2", "Request Data Export", "Click 'Export All Personal Data (GDPR Archive)' button."),
                        ("Step 3", "Download Archive", "Observe toast notification and automatic browser download of 'promentor_data_archive.zip'."),
                        ("Step 4", "Inspect Archive", "Open ZIP file and verify profile.json, sessions.json, and ledger_receipts.json exist."),
                        ("Step 5", "Request Account Deletion", "Scroll to Danger Zone and click 'Delete My Account Permanently'."),
                        ("Step 6", "Type Confirmation", "Type 'DELETE' into the modal confirmation input and enter account password."),
                        ("Step 7", "Confirm Deletion", "Click 'Permanently Delete Account' button.")
                    ],
                    "expected_ui": "ZIP file downloads directly. Deletion modal requires explicit typing confirmation with red destructive action button. Upon deletion, user is immediately logged out and redirected to homepage with confirmation message.",
                    "expected_network": "POST /api/v1/users/export-data returns HTTP 200 with application/zip stream. DELETE /api/v1/users/me returns HTTP 200 with {'success': true}.",
                    "expected_db": "Table 'users': email='deleted_user_uuid@stage.getpromentor.com', status='deleted', deleted_at=NOW(), password_hash scrubbed. Table 'user_sessions' wiped.",
                    "edge_cases": "Attempting to delete account with an active in-flight paid session or unsettled escrow balance returns HTTP 400 with 'Cannot delete account with upcoming scheduled sessions or pending payouts'."
                }
            ]
        },
        {
            "id": 2,
            "title": "Mentor Discovery, Semantic Search & Intelligent Matching",
            "desc": "Algorithmic mentor catalog, multi-faceted filtering, vector-based semantic search, peer endorsements, and mentor profile discovery.",
            "features": [
                {
                    "id": "MATCH-01",
                    "title": "Public Mentor Catalog with Multi-Attribute Faceted Filtering",
                    "role": "Public / Mentee",
                    "url": "https://stage.getpromentor.com/mentors",
                    "endpoints": "GET /api/v1/matches/search",
                    "business_logic": "Allows mentees to filter through hundreds of verified mentors based on specialized domains, maximum hourly rates, years of experience, languages spoken, and overall star ratings.",
                    "architecture": "Executes parameterized SQL queries against mentors and user_profiles tables with composite indexes on (status, hourly_rate_cents, rating). Utilizes Redis caching for high-frequency filter combinations (TTL 120s). Returns paginated records with total count and cursor.",
                    "prerequisites": "At least 10 seeded verified mentors across various categories (Software Engineering, Product Management, AI/ML).",
                    "browser_steps": [
                        ("Step 1", "Navigate to Mentors", "Click 'Browse Mentors' in top navigation bar."),
                        ("Step 2", "Apply Category Filter", "In left sidebar, select Category checkbox 'Software Engineering'."),
                        ("Step 3", "Set Price Range Slider", "Drag price range slider to maximum $150/hr."),
                        ("Step 4", "Filter by Rating", "Select '4.5 Stars & Above' radio button."),
                        ("Step 5", "Sort Results", "Change sort dropdown from 'Most Popular' to 'Highest Rated'."),
                        ("Step 6", "Verify Card List", "Observe that all rendered mentor cards match applied filter criteria.")
                    ],
                    "expected_ui": "Active filter pills appear above search results with individual 'x' dismiss icons. Mentor cards render avatar, verified badge, headline, price/hour, rating star count, and 'View Profile' button.",
                    "expected_network": "GET /api/v1/matches/search?category=software-engineering&max_price=15000&min_rating=4.5&sort=rating_desc returns HTTP 200 OK with array of mentor cards and pagination metadata.",
                    "expected_db": "Read-only query executing indexed lookup: SELECT * FROM mentors WHERE category = $1 AND hourly_rate_cents <= $2 AND rating >= $3 ORDER BY rating DESC LIMIT 20.",
                    "edge_cases": "Setting filters that yield 0 matches displays clean empty state graphic: 'No mentors match your selected filters. Try widening your price range or clearing filters' with a 'Reset Filters' button."
                },
                {
                    "id": "MATCH-02",
                    "title": "Semantic AI Search with Natural Language Queries",
                    "role": "Public / Mentee",
                    "url": "https://stage.getpromentor.com/mentors",
                    "endpoints": "GET /api/v1/matches/search?q=...",
                    "business_logic": "Enables users to search using conversational queries (e.g. 'help me prepare for staff engineer system design interviews at FAANG') rather than rigid keyword matching.",
                    "architecture": "User search query is transformed into a high-dimensional vector embedding via vector service. Performs cosine similarity search against pgvector / mentor_embeddings table combined with full-text search ts_vector ranking for hybrid search precision.",
                    "prerequisites": "Mentors seeded with technical bios, headlines, and indexed vector embeddings.",
                    "browser_steps": [
                        ("Step 1", "Locate Search Bar", "Focus on the primary search input at the top of /mentors."),
                        ("Step 2", "Enter Semantic Query", "Type 'transition from senior developer to engineering manager with 1-on-1 coaching'."),
                        ("Step 3", "Execute Search", "Press Enter or click magnifying glass icon."),
                        ("Step 4", "Review Results", "Observe that returned mentors include Directors and Engineering Managers with leadership coaching backgrounds even if exact keywords differ.")
                    ],
                    "expected_ui": "Search bar shows subtle animated pulse indicator during embedding lookup. Results list displays relevant match score tags (e.g. '98% Match for Engineering Management').",
                    "expected_network": "GET /api/v1/matches/search?q=transition+from+senior... returns HTTP 200 OK with relevance_score attribute attached to each mentor object.",
                    "expected_db": "Vector index lookup: SELECT *, 1 - (embedding <=> $1) AS similarity FROM mentor_embeddings ORDER BY similarity DESC LIMIT 10.",
                    "edge_cases": "Single character queries fall back gracefully to standard prefix search without invoking vector computation."
                },
                {
                    "id": "MATCH-03",
                    "title": "Comprehensive Mentor Profile Showcase & Portfolio",
                    "role": "Mentee",
                    "url": "https://stage.getpromentor.com/mentors/:id",
                    "endpoints": "GET /api/v1/users/:id/profile, GET /api/v1/reviews/user/:id",
                    "business_logic": "Presents a mentor's complete credentials, including work history, verified certificates, reviews with ratings distribution breakdown, mentorship packages, and availability calendar.",
                    "architecture": "Aggregates user, profile, verified credentials, aggregated review metrics, and active availability slots in a single optimized payload. Public profile view increments profile_views counter in analytics asynchronous queue.",
                    "prerequisites": "Verified mentor profile with active availability and at least 3 reviews.",
                    "browser_steps": [
                        ("Step 1", "Open Mentor Card", "From catalog, click 'View Profile' on mentor 'Sarah Jenkins'."),
                        ("Step 2", "Inspect Header", "Verify display of Verified Mentor checkmark, total completed sessions, and response time."),
                        ("Step 3", "Review Work Experience", "Scroll through Timeline showing past roles at Google and Stripe."),
                        ("Step 4", "Inspect Verified Credentials", "Click on verified certificate badge to review cryptographic verification hash."),
                        ("Step 5", "Read Mentee Reviews", "Inspect reviews tab with 5-star rating breakdown chart and individual mentee testimonials.")
                    ],
                    "expected_ui": "Sticky right-hand booking widget displays hourly rate, availability preview, and primary 'Book a Session' call-to-action button. Social proof badges render distinctly.",
                    "expected_network": "GET /api/v1/users/:id/profile returns HTTP 200 with full profile DTO. GET /api/v1/reviews/user/:id returns HTTP 200 with reviews array and aggregate rating breakdown.",
                    "expected_db": "Read from user_profiles, verified_credentials, and reviews tables. Analytics event queued: INSERT INTO analytics_events (event_type, target_id, timestamp) VALUES ('profile_view', ...).",
                    "edge_cases": "Navigating to a non-existent or inactive mentor ID returns HTTP 404 with friendly error page: 'Mentor profile not found or currently taking a hiatus'."
                },
                {
                    "id": "MATCH-04",
                    "title": "Peer Skill Endorsements & Competency Verification",
                    "role": "Authenticated Mentee",
                    "url": "https://stage.getpromentor.com/mentors/:id",
                    "endpoints": "POST /api/v1/matches/endorse",
                    "business_logic": "Allows mentees who have completed verified sessions with a mentor to endorse specific technical competencies, building crowd-verified domain authority.",
                    "architecture": "Enforces business rule: user can only endorse a skill if they have at least one completed paid session with that mentor. Unique constraint on (endorser_id, mentor_id, skill_name) prevents duplicate endorsements.",
                    "prerequisites": "Logged-in mentee with at least 1 completed session with the target mentor.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Mentor Profile", "Open profile of mentor previously booked."),
                        ("Step 2", "Locate Skills Section", "Scroll to 'Endorsed Skills & Competencies' area."),
                        ("Step 3", "Click Endorse Button", "Click the '+' thumbs-up icon beside 'Distributed Systems'."),
                        ("Step 4", "Confirm Endorsement", "Verify endorsement counter increments from 14 to 15 instantly."),
                        ("Step 5", "Verify Persisted State", "Refresh page and verify button reflects active 'Endorsed' state.")
                    ],
                    "expected_ui": "Endorsement button transitions to active filled state with subtle micro-interaction pop. Endorsement count updates in real time without full page reload.",
                    "expected_network": "POST /api/v1/matches/endorse with {'mentor_id': 'uuid', 'skill': 'Distributed Systems'} returns HTTP 200 OK with {'new_count': 15}.",
                    "expected_db": "Table 'skill_endorsements': Row inserted with mentor_id, endorser_id, skill='Distributed Systems', created_at=NOW().",
                    "edge_cases": "Mentee who has not completed a session with the mentor clicking endorse receives HTTP 403 Forbidden with toast: 'You must complete at least one session with this mentor before endorsing skills.'"
                },
                {
                    "id": "MATCH-05",
                    "title": "Mentee Bookmarking & Favorite Mentors List",
                    "role": "Authenticated Mentee",
                    "url": "https://stage.getpromentor.com/mentors",
                    "endpoints": "POST /api/v1/matches/favorites/:id, GET /api/v1/matches/favorites",
                    "business_logic": "Enables mentees to bookmark mentors of interest for quick access, comparison, and booking from their personal saved dashboard.",
                    "architecture": "Stores user favorites in user_favorites table with unique constraint on (user_id, mentor_id). Mentee dashboard queries this join table with cached mentor summaries.",
                    "prerequisites": "Logged-in mentee browsing mentor catalog.",
                    "browser_steps": [
                        ("Step 1", "Browse Catalog", "Navigate to /mentors."),
                        ("Step 2", "Click Heart Icon", "Click heart icon on top right corner of any mentor card."),
                        ("Step 3", "Verify Active State", "Heart icon fills with vibrant red color."),
                        ("Step 4", "Navigate to Saved Mentors", "Go to Mentee Dashboard -> 'Saved Mentors' tab."),
                        ("Step 5", "Verify Saved List", "Verify bookmarked mentor appears in saved grid with instant booking button.")
                    ],
                    "expected_ui": "Heart icon toggles between outlined and filled states. Toast notification confirms: 'Mentor saved to your favorites'. Saved tab shows count badge 'Saved (1)'.",
                    "expected_network": "POST /api/v1/matches/favorites/:id returns HTTP 200 with {'favorited': true}. GET /api/v1/matches/favorites returns HTTP 200 with array of saved mentors.",
                    "expected_db": "Table 'user_favorites': INSERT INTO user_favorites (user_id, mentor_id, created_at) VALUES (...).",
                    "edge_cases": "Clicking an already-favorited heart icon sends DELETE /api/v1/matches/favorites/:id and removes mentor from saved list cleanly."
                },
                {
                    "id": "MATCH-06",
                    "title": "Curated Category Exploration & Spotlight Mentors",
                    "role": "Public Visitor",
                    "url": "https://stage.getpromentor.com/categories",
                    "endpoints": "GET /api/v1/matches/categories, GET /api/v1/matches/spotlight",
                    "business_logic": "Showcases top-performing mentors categorized by professional domains (Engineering, Design, Executive Leadership, Career Transition) to guide undecided mentees.",
                    "architecture": "Category metrics are aggregated nightly via cron into category_stats cache table. Spotlight mentors are curated by admin promotion records with active date ranges and minimum 4.8 rating threshold.",
                    "prerequisites": "Categories seeded with descriptive banners, icons, and assigned mentors.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Categories", "Click 'Explore Categories' in header navigation."),
                        ("Step 2", "Select Domain", "Click 'Cloud Architecture & DevOps' category card."),
                        ("Step 3", "Inspect Spotlight Carousel", "Review 'Featured Mentors of the Week' horizontal carousel."),
                        ("Step 4", "View Mentors in Domain", "Scroll down to browse all 45 mentors offering services in this specialty.")
                    ],
                    "expected_ui": "Rich category hero banner with icons, average hourly rate, and active mentor count. Spotlight carousel auto-rotates with smooth CSS scroll snap.",
                    "expected_network": "GET /api/v1/matches/categories returns HTTP 200 with category list and counts. GET /api/v1/matches/spotlight returns HTTP 200 with featured mentor objects.",
                    "expected_db": "Cached query against categories and mentors tables.",
                    "edge_cases": "Categories with zero active mentors display 'New category launching soon! Join waitlist to be notified when mentors onboard.'"
                },
                {
                    "id": "MATCH-07",
                    "title": "Instant Mentor Availability Peek & Quick-Launch",
                    "role": "Mentee",
                    "url": "https://stage.getpromentor.com/mentors",
                    "endpoints": "GET /api/v1/sessions/availability/:id/next",
                    "business_logic": "Provides a quick popover preview of a mentor's next available 3 booking slots directly from the catalog card without requiring navigation to the full profile page.",
                    "architecture": "Calculates the earliest 3 upcoming open slots from availability_slots table that do not conflict with existing bookings in sessions table and respect the mentor's minimum notice buffer.",
                    "prerequisites": "Mentor with open availability slots in the next 7 days.",
                    "browser_steps": [
                        ("Step 1", "Hover Over Card", "In /mentors catalog, hover over 'Next Available' badge on mentor card."),
                        ("Step 2", "View Popover", "Observe popup showing next 3 open calendar dates and times."),
                        ("Step 3", "Click Quick Slot", "Click 'Tomorrow at 3:00 PM' slot directly in popover."),
                        ("Step 4", "Verify Checkout Redirect", "Observe direct navigation to booking checkout modal pre-filled with selected slot.")
                    ],
                    "expected_ui": "Lightweight floating tooltip/popover displays dates formatted in mentee's local timezone with 'Instant Book' button.",
                    "expected_network": "GET /api/v1/sessions/availability/:id/next returns HTTP 200 with {'slots': [{'start_time': '2026-11-29T15:00:00Z', ...}]}.",
                    "expected_db": "Indexed availability lookup checking start_time > NOW() + notice_buffer with LEFT JOIN on confirmed sessions.",
                    "edge_cases": "If mentor has no availability in the next 14 days, badge displays 'Next available in 2+ weeks' with button 'Request Custom Time'."
                }
            ]
        },
        {
            "id": 3,
            "title": "Session Scheduling, Calendars & Availability Engine",
            "desc": "Recurring availability matrices, buffer management, calendar sync feeds (RFC 5545), rescheduling state machines, and cancellation policies.",
            "features": [
                {
                    "id": "SESS-01",
                    "title": "Mentor Recurring Weekly Availability Matrix & Buffer Management",
                    "role": "Mentor",
                    "url": "https://stage.getpromentor.com/mentor/availability",
                    "endpoints": "GET /api/v1/sessions/availability, POST /api/v1/sessions/availability",
                    "business_logic": "Enables mentors to define their weekly open hours, session duration options (30m, 45m, 60m), inter-session buffer periods (e.g. 15 min rest), and minimum advance notice (e.g. 24 hours).",
                    "architecture": "Availability slots are stored in availability_slots table referencing mentor_id, day_of_week (0-6), start_time_utc, and end_time_utc. Dynamic slot generator clips slots by booked sessions, pending holds, and blackout dates.",
                    "prerequisites": "Logged-in verified mentor on /mentor/availability.",
                    "browser_steps": [
                        ("Step 1", "Navigate to Availability", "Go to Mentor Portal -> 'Availability & Hours'."),
                        ("Step 2", "Enable Weekdays", "Toggle active switches for Monday, Wednesday, and Friday."),
                        ("Step 3", "Add Time Ranges", "Set Monday hours: 09:00 - 12:00 and 14:00 - 17:00."),
                        ("Step 4", "Set Buffer Time", "Select '15 minutes' in 'Inter-session buffer' dropdown."),
                        ("Step 5", "Set Notice Window", "Select '24 hours in advance' under Minimum Booking Notice."),
                        ("Step 6", "Save Schedule", "Click 'Save Availability Schedule' button.")
                    ],
                    "expected_ui": "Interactive weekly calendar updates visually with shaded green availability blocks. Success toast confirms: 'Weekly schedule updated successfully.'",
                    "expected_network": "POST /api/v1/sessions/availability with slots payload returns HTTP 200 OK.",
                    "expected_db": "Table 'availability_slots': Upserts active slot definitions for mentor_id. Table 'mentor_settings': buffer_minutes=15, notice_hours=24 updated.",
                    "edge_cases": "Overlapping slot ranges on the same day trigger client-side validation error: 'Time slots cannot overlap' and prevent form submission."
                },
                {
                    "id": "SESS-02",
                    "title": "Custom Date Blackout & Vacation Overrides",
                    "role": "Mentor",
                    "url": "https://stage.getpromentor.com/mentor/availability",
                    "endpoints": "POST /api/v1/sessions/availability/blackouts",
                    "business_logic": "Allows mentors to block specific calendar days or date ranges (holidays, personal leave) without modifying their standard recurring weekly schedule.",
                    "architecture": "Blackouts reside in availability_blackouts table with mentor_id, start_date, end_date, and reason. Slot generation algorithm excludes all slots overlapping with an active blackout.",
                    "prerequisites": "Mentor with active weekly availability.",
                    "browser_steps": [
                        ("Step 1", "Open Blackouts Tab", "In Availability page, click 'Vacations & Blackout Dates' tab."),
                        ("Step 2", "Add Blackout", "Click 'Add Blackout Period' button."),
                        ("Step 3", "Pick Dates", "Select Date Range: Dec 24, 2026 to Jan 2, 2027 in datepicker."),
                        ("Step 4", "Input Reason", "Type 'Winter Holiday Break' in Reason field."),
                        ("Step 5", "Save Blackout", "Click 'Confirm Blackout' button.")
                    ],
                    "expected_ui": "The selected dates appear in the Blackout List table with red 'Unavailable' tags. Public calendar preview reflects greyed out dates.",
                    "expected_network": "POST /api/v1/sessions/availability/blackouts with {'start_date': '2026-12-24', 'end_date': '2027-01-02', 'reason': 'Winter Holiday Break'} returns HTTP 201.",
                    "expected_db": "Table 'availability_blackouts': Row inserted with mentor_id, start_date, end_date, reason.",
                    "edge_cases": "Setting a blackout on a date where a confirmed session already exists displays warning modal: 'You have 2 booked sessions during this period. Please reschedule them first.'"
                },
                {
                    "id": "SESS-03",
                    "title": "Mentee 1-on-1 Session Slot Selection & Booking Flow",
                    "role": "Mentee",
                    "url": "https://stage.getpromentor.com/mentors/:id/book",
                    "endpoints": "GET /api/v1/sessions/availability/:id, POST /api/v1/sessions",
                    "business_logic": "Enables mentees to browse open mentor slots, choose meeting duration, input learning goals, and lock the slot into escrow checkout.",
                    "architecture": "Frontend requests calculated slots for selected month. Slots are rendered in mentee's local timezone. Booking request creates session with status='pending_payment' and acquires a 10-minute temporary Redis lock to prevent double booking.",
                    "prerequisites": "Logged-in mentee on mentor booking page.",
                    "browser_steps": [
                        ("Step 1", "Open Booking Interface", "Click 'Book a Session' on mentor profile."),
                        ("Step 2", "Select Duration", "Choose '60 Minutes' session pill."),
                        ("Step 3", "Pick Date", "Click on date in calendar with available slot dots (e.g. Next Tuesday)."),
                        ("Step 4", "Select Time Slot", "Click '10:00 AM' slot button."),
                        ("Step 5", "Enter Goals", "Type learning objectives into 'What would you like to achieve?' textarea."),
                        ("Step 6", "Proceed to Payment", "Click 'Continue to Payment' button.")
                    ],
                    "expected_ui": "Selected slot highlights with deep indigo border. Summary card reflects: Mentor Name, Date, Local Time, Duration, and Price. Redirects to Stripe Checkout modal.",
                    "expected_network": "POST /api/v1/sessions with {'mentor_id': '...', 'start_time': '2026-12-01T10:00:00Z', 'duration_minutes': 60, 'goals': '...'} returns HTTP 201 with session_id.",
                    "expected_db": "Table 'sessions': Row created with status='pending_payment', client_id, mentor_id, scheduled_at, duration_minutes=60.",
                    "edge_cases": "Two mentees selecting the same slot simultaneously: First checkout locks slot in Redis; second mentee receives HTTP 409 'Slot was just taken by another user. Please choose another time.'"
                },
                {
                    "id": "SESS-04",
                    "title": "Recurring Mentorship Series & Multi-Session Packages",
                    "role": "Mentee",
                    "url": "https://stage.getpromentor.com/mentors/:id/packages",
                    "endpoints": "POST /api/v1/sessions/recurring",
                    "business_logic": "Allows mentees to purchase recurring multi-week mentorship packages (e.g. 4 weekly sessions) with bundled discounts, guaranteeing a consistent weekly time slot.",
                    "architecture": "Creates a parent recurring_series record linked to multiple child session rows, all sharing the same recurrence_pattern. Escrow locks full package amount and releases funds sequentially per session.",
                    "prerequisites": "Mentor offering a 4-week mentorship package.",
                    "browser_steps": [
                        ("Step 1", "Select Package", "On mentor profile Packages tab, click '4-Week Deep Dive' package."),
                        ("Step 2", "Choose Recurrence Slot", "Select 'Every Thursday at 2:00 PM'."),
                        ("Step 3", "Review Dates", "Verify listed 4 consecutive session dates."),
                        ("Step 4", "Submit Booking", "Click 'Book 4-Week Package' and complete payment.")
                    ],
                    "expected_ui": "Package card displays 'Save 15%' discount badge. Success screen displays 4 scheduled dates with 'Add all to Calendar' button.",
                    "expected_network": "POST /api/v1/sessions/recurring with {'mentor_id': '...', 'package_id': '...', 'start_date': '...', 'count': 4} returns HTTP 201.",
                    "expected_db": "Table 'recurring_series': Parent row created. Table 'sessions': 4 rows created with recurring_series_id set.",
                    "edge_cases": "If mentor has a blackout date on week 3 of 4, scheduling engine skips blackout week and schedules the 4th session on week 5, clearly notifying mentee."
                },
                {
                    "id": "SESS-05",
                    "title": "Automatic Timezone Normalization & Cross-Region Coordination",
                    "role": "All Users",
                    "url": "https://stage.getpromentor.com/mentee/sessions",
                    "endpoints": "GET /api/v1/sessions/my",
                    "business_logic": "Prevents missed meetings across global regions by normalizing all backend times to UTC and rendering slots in the user's detected or chosen browser timezone with daylight saving adjustments.",
                    "architecture": "Database stores all timestamps in UTC (timestamptz). Backend APIs output ISO 8601 strings with 'Z' suffix. Frontend uses Intl.DateTimeFormat with user's IANA timezone identifier to render localized representations.",
                    "prerequisites": "Mentor in Tokyo (UTC+9) and Mentee in New York (UTC-5).",
                    "browser_steps": [
                        ("Step 1", "View Sessions", "Navigate to /mentee/sessions in New York browser."),
                        ("Step 2", "Verify Local Time", "Observe session scheduled for 9:00 PM EST."),
                        ("Step 3", "Simulate Travel", "Change browser timezone setting or profile timezone to 'Europe/London' (UTC+0)."),
                        ("Step 4", "Observe Recalculation", "Verify session time instantly displays as '2:00 AM GMT' next day with clear timezone label.")
                    ],
                    "expected_ui": "Every time indicator shows time, date, and 3-letter/offset timezone badge (e.g. '09:00 AM EST (UTC-5)'). Hovering shows UTC equivalent.",
                    "expected_network": "GET /api/v1/sessions/my returns UTC timestamp: {'scheduled_at': '2026-12-01T14:00:00Z'}.",
                    "expected_db": "PostgreSQL timestamptz stores raw UTC instant 2026-12-01 14:00:00+00.",
                    "edge_cases": "Sessions booked across daylight savings transition boundaries calculate correct 60-minute duration without drift."
                },
                {
                    "id": "SESS-06",
                    "title": "Automated RFC 5545 iCalendar (.ics) and Webcal Live Feed Subscriptions",
                    "role": "All Users",
                    "url": "https://stage.getpromentor.com/mentee/calendar-sync",
                    "endpoints": "GET /api/v1/sessions/calendar/feed.ics?token=...",
                    "business_logic": "Provides a live subscription URL that users can add to Apple Calendar, Outlook, or Google Calendar to automatically synchronize ProMentor sessions with their primary calendar app.",
                    "architecture": "Generates RFC 5545 standard VCALENDAR payload with VEVENT components for confirmed upcoming sessions. Protected by cryptographically secure per-user calendar token. Cached in Redis with 15-minute TTL.",
                    "prerequisites": "Authenticated user with at least one confirmed upcoming session.",
                    "browser_steps": [
                        ("Step 1", "Open Calendar Sync Settings", "Navigate to /mentee/calendar-sync."),
                        ("Step 2", "Copy Feed URL", "Click 'Copy Webcal Subscription URL' button."),
                        ("Step 3", "Open External Calendar", "In Apple Calendar or Google Calendar, select 'Subscribe to Calendar'."),
                        ("Step 4", "Paste Feed URL", "Paste webcal://... URL and confirm subscription."),
                        ("Step 5", "Verify Events", "Verify ProMentor sessions appear with meeting link, mentor name, and agenda.")
                    ],
                    "expected_ui": "Feed URL displayed with mask toggle and one-click copy button. Instructions provided for Google, Apple, and Outlook calendars.",
                    "expected_network": "GET /api/v1/sessions/calendar/feed.ics?token=... returns HTTP 200 with Content-Type: text/calendar; charset=utf-8.",
                    "expected_db": "Read from sessions table where user_id matches token owner and status='confirmed'.",
                    "edge_cases": "Invalid or revoked calendar token returns HTTP 401 Unauthorized with empty calendar stream."
                },
                {
                    "id": "SESS-07",
                    "title": "One-Click Instant Calendar Links (Google, Outlook, Apple)",
                    "role": "All Users",
                    "url": "https://stage.getpromentor.com/mentee/sessions/:id",
                    "endpoints": "GET /api/v1/sessions/:id/calendar-links",
                    "business_logic": "Enables users to add an individual session to their personal calendar with a single click right after booking confirmation.",
                    "architecture": "Constructs direct web links for Google Calendar (calendar.google.com/render?action=TEMPLATE...), Office 365, and direct .ics download with pre-populated session title, video call URL, and prework notes.",
                    "prerequisites": "Confirmed session on session detail page.",
                    "browser_steps": [
                        ("Step 1", "Open Session Details", "Navigate to confirmed session detail view."),
                        ("Step 2", "Click Add to Calendar", "Click 'Add to Calendar' dropdown button."),
                        ("Step 3", "Select Google Calendar", "Click 'Google Calendar' option."),
                        ("Step 4", "Verify New Tab", "Observe new browser tab opens to Google Calendar with pre-filled title, date, time, and meet link."),
                        ("Step 5", "Save Event", "Click 'Save' in Google Calendar.")
                    ],
                    "expected_ui": "Dropdown menu displays brand icons for Google, Outlook, and Apple Calendar (.ics file download).",
                    "expected_network": "GET /api/v1/sessions/:id/calendar-links returns HTTP 200 with {'google_url': '...', 'outlook_url': '...', 'ics_url': '...'}.",
                    "expected_db": "Read query on sessions table.",
                    "edge_cases": "Cancelled sessions disable calendar buttons and show strike-through badge."
                },
                {
                    "id": "SESS-08",
                    "title": "Mutually Confirmed Session Rescheduling Workflow",
                    "role": "Mentee or Mentor",
                    "url": "https://stage.getpromentor.com/mentee/sessions/:id",
                    "endpoints": "POST /api/v1/sessions/:id/reschedule",
                    "business_logic": "Allows either party to propose a new session time. The session enters a 'reschedule_pending' state until the other party accepts the new slot.",
                    "architecture": "Updates session status to 'reschedule_requested'. Stores proposed_start_time and requested_by. Dispatches notification to peer. If accepted, status returns to 'confirmed' with updated scheduled_at.",
                    "prerequisites": "Confirmed session scheduled at least 24 hours in the future.",
                    "browser_steps": [
                        ("Step 1", "Open Session Page", "Go to /mentee/sessions/:id."),
                        ("Step 2", "Click Reschedule", "Click 'Reschedule Session' button."),
                        ("Step 3", "Select New Slot", "Choose new available slot from mentor's calendar."),
                        ("Step 4", "Input Reason", "Type reason: 'Conflict with team deploy' in message box."),
                        ("Step 5", "Submit Proposal", "Click 'Send Reschedule Request'."),
                        ("Step 6", "Verify Pending Banner", "Verify session page displays yellow banner: 'Reschedule request sent. Awaiting mentor confirmation.'")
                    ],
                    "expected_ui": "Yellow status pill 'Reschedule Requested'. Action buttons disabled until peer confirms or rejects proposal.",
                    "expected_network": "POST /api/v1/sessions/:id/reschedule with {'new_start_time': '2026-12-05T14:00:00Z', 'reason': '...'} returns HTTP 200.",
                    "expected_db": "Table 'sessions': status='reschedule_requested', proposed_start_time, reschedule_reason. Notification row created for peer.",
                    "edge_cases": "Rescheduling less than 2 hours before session start is blocked by policy: 'Sessions cannot be rescheduled within 2 hours of start time. Please contact support.'"
                },
                {
                    "id": "SESS-09",
                    "title": "Tiered Cancellation Policy & Automated Refund Calculations",
                    "role": "Mentee",
                    "url": "https://stage.getpromentor.com/mentee/sessions/:id",
                    "endpoints": "POST /api/v1/sessions/:id/cancel",
                    "business_logic": "Enforces platform cancellation policy with tiered refunds: >24h notice = 100% refund; 12-24h notice = 50% refund; <12h notice = no refund (escrow paid to mentor for reserved time).",
                    "architecture": "Calculates hours remaining until scheduled_at. Computes refund percentage based on mentor cancellation tier. Executes automated Stripe refund for eligible amount, generates reversing financial ledger entries, releases escrow hold, and frees availability slot.",
                    "prerequisites": "Confirmed paid session scheduled in future.",
                    "browser_steps": [
                        ("Step 1", "Open Session", "Go to /mentee/sessions/:id."),
                        ("Step 2", "Click Cancel", "Click 'Cancel Session' link in danger area."),
                        ("Step 3", "Review Refund Preview", "Modal displays: 'Notice: 36 hours. You are eligible for a 100% refund ($150.00)'."),
                        ("Step 4", "Select Reason", "Choose cancellation reason from dropdown."),
                        ("Step 5", "Confirm Cancellation", "Click 'Confirm Cancellation & Refund' button.")
                    ],
                    "expected_ui": "Cancellation dialog calculates and displays exact dollar refund in bold green text. After confirmation, session status transitions to red 'Cancelled' badge with refund receipt.",
                    "expected_network": "POST /api/v1/sessions/:id/cancel with {'reason': 'Schedule conflict'} returns HTTP 200 with {'refund_amount_cents': 15000, 'refund_percentage': 100}.",
                    "expected_db": "Table 'sessions': status='cancelled', cancelled_at=NOW(), refund_amount_cents=15000. Table 'financial_ledger': Reversal entries recorded. Table 'escrow_holds': status='refunded'.",
                    "edge_cases": "Cancelling within 2 hours of session start displays: 'Notice: Less than 12 hours. In accordance with policy, this cancellation is non-refundable.' Escrow is marked payable to mentor."
                },
                {
                    "id": "SESS-10",
                    "title": "Mutual Completion Confirmation & Session Sign-Off",
                    "role": "Mentee or Mentor",
                    "url": "https://stage.getpromentor.com/mentee/sessions/:id",
                    "endpoints": "POST /api/v1/sessions/:id/complete",
                    "business_logic": "Marks a session as successfully completed, triggering escrow fund settlement to mentor's platform balance and unlocking the review submission form.",
                    "architecture": "Sessions transition to 'completed'. Escrow worker processes settlement, releases funds into mentor's payable balance minus platform take-rate, and dispatches review invitation notifications.",
                    "prerequisites": "Session whose scheduled end time has elapsed.",
                    "browser_steps": [
                        ("Step 1", "Open Ended Session", "Navigate to session detail page after meeting ends."),
                        ("Step 2", "Inspect Completion Prompt", "Verify banner: 'Did your session take place?' with 'Yes, Mark Complete' and 'Report Issue' buttons."),
                        ("Step 3", "Click Confirm Complete", "Click 'Yes, Mark Complete'."),
                        ("Step 4", "Verify Review Redirect", "Observe prompt to leave a 5-star review for the mentor.")
                    ],
                    "expected_ui": "Session status updates to green 'Completed' badge. Review card opens with star rating selectors.",
                    "expected_network": "POST /api/v1/sessions/:id/complete returns HTTP 200 with {'status': 'completed'}.",
                    "expected_db": "Table 'sessions': status='completed', completed_at=NOW(). Table 'escrow_holds': status='settled'. Table 'financial_ledger': Escrow liability moved to mentor payable balance.",
                    "edge_cases": "If neither party marks complete within 48 hours of scheduled end, automated system cron auto-completes session and releases escrow unless a dispute was opened."
                }
            ]
        }
    ]

print("Chapters 1 to 3 defined.")
