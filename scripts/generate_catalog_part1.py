#!/usr/bin/env python3
"""
Catalog generator for ProMentor Specification Manual.
Generates all 125 features across 14 chapters and saves to scripts/features_catalog.py.
"""

import sys
import os

# Import existing Ch 1 to 3
sys.path.append('scripts')
from features_ch1_to_ch7 import get_chapters_1_to_7

def build_full_catalog():
    chapters = get_chapters_1_to_7()
    
    # Add MATCH-08 to Chapter 2 so Chapter 2 has 8 features
    ch2 = chapters[1]
    ch2["features"].append({
        "id": "MATCH-08",
        "title": "Mentor Recommendation Engine & Personalized Mentee Feed",
        "role": "Authenticated Mentee",
        "url": "https://stage.getpromentor.com/mentee/recommendations",
        "endpoints": "GET /api/v1/recommendations/mentors, POST /api/v1/recommendations/feedback",
        "business_logic": "Delivers a personalized list of top recommended mentors tailored to the mentee's current career goals, skill gaps, learning speed, and budget. It learns from positive clicks and booking histories to continuously refine relevance.",
        "architecture": "Calculates cosine similarity between mentee interest vector (stored in mentee_goals and user_profiles) and mentor skill embeddings. Caches top 20 recommendations per mentee in Redis with a 6-hour TTL. Fallback to popularity scoring if cold start.",
        "prerequisites": "Logged-in mentee with at least 3 skills or goals selected in their profile.",
        "browser_steps": [
            ("Step 1", "Open Mentee Dashboard", "Navigate to https://stage.getpromentor.com/mentee/dashboard."),
            ("Step 2", "Locate Recommendations", "Find 'Recommended for You' carousel beneath upcoming sessions."),
            ("Step 3", "Inspect Match Score", "Hover over match badge '98% Match for Go & Distributed Systems'."),
            ("Step 4", "Cycle Recommendations", "Click arrow controls to paginate through recommended mentor cards."),
            ("Step 5", "Provide Relevance Feedback", "Click 'Not relevant' icon on a mentor card to tune recommendation algorithm.")
        ],
        "expected_ui": "Cards show match percentage badge, shared skills highlighted in bold indigo, and quick-action 'Book Free Intro' button.",
        "expected_network": "GET /api/v1/recommendations/mentors returns HTTP 200 with JSON list of recommended mentor summaries and similarity scores.",
        "expected_db": "Redis key cache:recs:mentee:{id} queried. On feedback, table 'recommendation_feedback' records mentee_id, mentor_id, feedback_type='dismiss'.",
        "edge_cases": "Brand new mentee with empty profile triggers cold-start heuristic displaying top-rated global mentors with informative banner."
    })
    
    # Now let's define Chapter 4 to 14
    
    # ─── CHAPTER 4: Video Conferencing & Real-Time Collaboration (9 features) ───
    ch4 = {
        "id": 4,
        "title": "Live Video Conferencing & Real-Time Collaboration",
        "desc": "High-fidelity WebRTC audiovisual communication, LiveKit integration, screen sharing, ephemeral in-call chat, interactive whiteboard, shared code editor, and cloud recording.",
        "features": [
            {
                "id": "MEET-01",
                "title": "WebRTC Video Room Initialization & Token Generation",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "POST /api/v1/meetings/:id/token, GET /api/v1/meetings/:id/status",
                "business_logic": "Provides secure, authenticated entry into scheduled video meetings. Users can enter starting 10 minutes prior to scheduled start time and are granted role-specific WebRTC participant tokens.",
                "architecture": "Issues signed LiveKit JWT access tokens containing identity, room_name (session UUID), and grant permissions (canPublish, canSubscribe, canPublishData). Enforces session participant ownership via database lookup before token issuance.",
                "prerequisites": "Confirmed session scheduled within current active window (+-10 minutes).",
                "browser_steps": [
                    ("Step 1", "Navigate to Session", "Go to https://stage.getpromentor.com/mentee/sessions and locate upcoming confirmed session."),
                    ("Step 2", "Click Join Room", "Click 'Join Video Call' button."),
                    ("Step 3", "Grant Device Access", "Accept browser prompt for camera and microphone permissions."),
                    ("Step 4", "Audio/Video Preview", "Verify self-video preview renders in pre-call staging lobby."),
                    ("Step 5", "Enter Room", "Click 'Enter Meeting' button.")
                ],
                "expected_ui": "Pre-call lobby renders video mirror with audio level meter. Upon entering, grid displays remote participant tile or 'Waiting for other party' placeholder.",
                "expected_network": "POST /api/v1/meetings/:id/token returns HTTP 200 with {'token': 'eyJhbGciOi...', 'server_url': 'wss://meet.stage.getpromentor.com'}. WebSocket connects to LiveKit SFU.",
                "expected_db": "Table 'sessions': room_status updated to 'in_progress'. Table 'meeting_participants': record created with joined_at timestamp.",
                "edge_cases": "Attempting to join more than 15 minutes before scheduled start time displays countdown timer: 'Meeting room opens at 1:50 PM'."
            },
            {
                "id": "MEET-02",
                "title": "Camera, Microphone, and Audio Output Device Configuration",
                "role": "Meeting Participant",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "Client-side WebRTC MediaDevices API",
                "business_logic": "Enables users to toggle audio/video mute states, select external cameras/microphones/headphones, and switch devices mid-call without interrupting WebRTC peer connection.",
                "architecture": "Utilizes navigator.mediaDevices.enumerateDevices() and getUserMedia() constraints. LiveKit client track management dynamically replaces track on publisher without renegotiation lag.",
                "prerequisites": "Active meeting room session with connected media devices.",
                "browser_steps": [
                    ("Step 1", "Open Device Settings", "Click gear icon in meeting bottom control bar."),
                    ("Step 2", "Select Microphone", "Choose external USB microphone from dropdown menu."),
                    ("Step 3", "Test Audio Level", "Speak aloud and verify green audio input visualizer bar fluctuates."),
                    ("Step 4", "Switch Camera", "Select HD Webcam from camera dropdown and verify video stream switches."),
                    ("Step 5", "Close Settings", "Click outside modal or close button.")
                ],
                "expected_ui": "Settings modal shows live video preview square and dynamic audio bar graph. Mute icon toggles between active green and muted red slash.",
                "expected_network": "Zero backend REST calls. LiveKit data packet signals mute state to remote peer over WebRTC SCTP data channel.",
                "expected_db": "Local browser localStorage caches 'preferred_mic_id' and 'preferred_cam_id' for future sessions.",
                "edge_cases": "Disconnecting a USB headset during an active call gracefully falls back to default system audio without freezing video."
            },
            {
                "id": "MEET-03",
                "title": "Real-Time Screen Sharing with Audio Passthrough",
                "role": "Meeting Participant",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "Client-side navigator.mediaDevices.getDisplayMedia()",
                "business_logic": "Allows mentors and mentees to share their entire display, application window, or browser tab with high frame rate (30fps) and system audio for code reviews and design teardowns.",
                "architecture": "Calls getDisplayMedia({video: {cursor: 'always'}, audio: true}). Creates a secondary video track on LiveKit SFU with ScreenShare source. Remote peer automatically scales layout to spotlight view.",
                "prerequisites": "Active meeting room in browser supporting getDisplayMedia.",
                "browser_steps": [
                    ("Step 1", "Click Share Screen", "Click 'Share Screen' monitor icon in meeting toolbar."),
                    ("Step 2", "Select Source", "Choose 'Entire Screen' or 'Application Window' in browser native picker."),
                    ("Step 3", "Enable System Audio", "Check 'Share system audio' checkbox in dialog."),
                    ("Step 4", "Confirm Share", "Click 'Share' button in browser modal."),
                    ("Step 5", "Verify Spotlight", "Verify meeting layout shifts to large screen view with remote avatar in picture-in-picture."),
                    ("Step 6", "Stop Sharing", "Click floating 'Stop Sharing' bar or icon.")
                ],
                "expected_ui": "Local participant sees blue border indicator. Remote participant sees crisp 1080p stream with low latency (<200ms).",
                "expected_network": "LiveKit SFU negotiates WebRTC track publication: TrackPublished event for video source 'screen_share'.",
                "expected_db": "Table 'session_telemetry': records screenshare_started_at and screenshare_ended_at for quality analytics.",
                "edge_cases": "If user denies screen share permission in browser picker, interface displays non-intrusive toast: 'Screen sharing permission was dismissed'."
            },
            {
                "id": "MEET-04",
                "title": "In-Call Ephemeral Text Chat & File Sharing",
                "role": "Meeting Participant",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "POST /api/v1/meetings/:id/files, LiveKit DataChannel",
                "business_logic": "Enables participants to exchange text notes, links, code snippets, and files in real-time during the call without leaving the video viewport.",
                "architecture": "Text messages sent via WebRTC reliable data channel for sub-50ms peer delivery. File uploads sent via multipart POST to backend file server, returning short signed download URLs broadcast over data channel.",
                "prerequisites": "Active video meeting session with mentor and mentee present.",
                "browser_steps": [
                    ("Step 1", "Open Chat Sidebar", "Click chat bubble icon in top right meeting toolbar."),
                    ("Step 2", "Type Message", "Enter 'Here is the link to the GitHub repository: https://github.com/example/repo'."),
                    ("Step 3", "Send Message", "Press Enter or click send paper-airplane icon."),
                    ("Step 4", "Attach File", "Click paperclip icon, select 'architecture_diagram.png' (under 10MB)."),
                    ("Step 5", "Verify Remote Delivery", "Observe message and download pill render instantly in chat feed.")
                ],
                "expected_ui": "Sidebar slides in from right. Unread badge counter increments on chat icon when sidebar is collapsed. Links auto-render as clickable hyperlinks.",
                "expected_network": "WebRTC DataChannel packet sent for text. File upload triggers POST /api/v1/meetings/:id/files -> HTTP 201 with file URL.",
                "expected_db": "Chat messages stored in Redis list room_chat:{room_id} with 24h TTL; files saved to object storage bucket.",
                "edge_cases": "Attempting to upload file larger than 25MB triggers immediate client toast: 'File exceeds 25MB limit'."
            },
            {
                "id": "MEET-05",
                "title": "Collaborative Interactive Whiteboard & Sketching Canvas",
                "role": "Meeting Participant",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "WebSocket /api/v1/whiteboard/:id",
                "business_logic": "Provides a shared digital canvas for architectural diagramming, mind-mapping, and wireframing during mentorship sessions, with simultaneous multi-user sketching.",
                "architecture": "HTML5 Canvas backed by CRDT (Conflict-free Replicated Data Type) or vector command stream over WebSocket. Transmits drawing vectors (pencil, rect, circle, arrow, text) with user-specific cursor colors.",
                "prerequisites": "Active meeting call with collaborative tools enabled.",
                "browser_steps": [
                    ("Step 1", "Open Whiteboard", "Click 'Collaborate' button in meeting toolbar and select 'Whiteboard'."),
                    ("Step 2", "Select Tool", "Click Rectangle tool from left toolbar."),
                    ("Step 3", "Draw Element", "Click and drag on canvas to draw a server box."),
                    ("Step 4", "Add Text Label", "Double-click inside box and type 'API Gateway'."),
                    ("Step 5", "Observe Remote Draw", "Verify other participant's cursor and strokes appear in real time."),
                    ("Step 6", "Export Canvas", "Click 'Export as PNG' button to download snapshot.")
                ],
                "expected_ui": "Infinite canvas overlay opens with tool palette (pen, shapes, text, eraser, clear). Remote participant cursor displays colored name tag.",
                "expected_network": "WebSocket frames: {'action': 'draw_stroke', 'points': [...], 'color': '#4F46E5'}. Export triggers client canvas.toBlob() download.",
                "expected_db": "Whiteboard vector state snapshot saved to 'whiteboard_sessions' table upon meeting conclusion.",
                "edge_cases": "Network disconnect triggers automatic reconnection attempt with vector state re-synchronization on reconnect."
            },
            {
                "id": "MEET-06",
                "title": "Shared Code Editor with Multi-Cursor Syntax Highlighting",
                "role": "Meeting Participant",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "WebSocket /api/v1/code-collab/:id",
                "business_logic": "Enables mentor and mentee to review, write, and debug code collaboratively with syntax highlighting for 20+ programming languages and simultaneous cursor awareness.",
                "architecture": "Integrates Monaco Editor with operational transformation (OT) over WebSocket. Synchronizes text edits, cursor positions, selections, and language modes between participants.",
                "prerequisites": "Active video session with code collaboration mode active.",
                "browser_steps": [
                    ("Step 1", "Toggle Code Editor", "Click 'Collaborate' -> 'Code Editor' in meeting toolbar."),
                    ("Step 2", "Select Language", "Select 'Go' from language dropdown."),
                    ("Step 3", "Write Code", "Type 'package main\n\nfunc main() {\n    println(\"Hello, ProMentor!\")\n}'."),
                    ("Step 4", "Observe Remote Cursor", "Observe peer's blinking orange cursor and real-time typing."),
                    ("Step 5", "Format Code", "Press Alt+Shift+F to trigger auto-formatting.")
                ],
                "expected_ui": "Monaco editor dark theme renders side-by-side with video gallery. Syntax highlighting, line numbers, and mini-map display accurately.",
                "expected_network": "WebSocket messages with delta operations: {'type': 'edit', 'range': [...], 'text': '...'}.",
                "expected_db": "Code buffer periodically synced to Redis key room_code:{room_id}; final code exported to mentee notes upon session exit.",
                "edge_cases": "Simultaneous typing on the exact same character position resolved cleanly via Operational Transformation without character loss."
            },
            {
                "id": "MEET-07",
                "title": "Real-Time Network Quality & WebRTC Statistics HUD",
                "role": "Meeting Participant",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "Client-side RTCPeerConnection.getStats()",
                "business_logic": "Monitors connection health continuously, alerting users to high packet loss, jitter, or low bandwidth, and automatically downgrading video resolution to preserve clear audio.",
                "architecture": "Poller queries getStats() every 2000ms. Calculates round-trip time (RTT), jitter, packet loss percentage, and active bitrate. LiveKit Dynacast dynamically pauses unviewed video layers.",
                "prerequisites": "Active video call.",
                "browser_steps": [
                    ("Step 1", "Inspect Network Indicator", "Look at signal bars icon next to user name in video tile."),
                    ("Step 2", "Open Network HUD", "Click network bars icon to toggle diagnostic stats HUD."),
                    ("Step 3", "Review Metrics", "Check RTT (ms), Video Bitrate (kbps), Frame Rate (fps), and Packet Loss (%)."),
                    ("Step 4", "Simulate Throttle", "Throttle network to 'Slow 3G' in Chrome DevTools Network panel."),
                    ("Step 5", "Verify Adaptive Degradation", "Verify video resolution scales down to 360p while audio stays crystal clear.")
                ],
                "expected_ui": "HUD overlay displays live mini-charts. Warning badge 'Weak Connection - Audio Prioritized' displays if packet loss > 5%.",
                "expected_network": "No HTTP calls. RTCPeerConnection stats polled locally. Simulcast layers scale from 720p to 360p or 180p.",
                "expected_db": "Table 'session_quality_metrics': records average_rtt, packet_loss_pct, and disconnect_count on call termination.",
                "edge_cases": "Total network drop triggers 'Reconnecting...' modal with 30-second grace timer before returning to lobby."
            },
            {
                "id": "MEET-08",
                "title": "In-Call Emoji Reactions & Virtual Hand Raising",
                "role": "Meeting Participant",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "LiveKit DataChannel broadcast",
                "business_logic": "Provides non-verbal engagement mechanisms during mentoring sessions, allowing users to express quick approval, celebration, or signal a question without interrupting speech.",
                "architecture": "Publishes lightweight ephemeral JSON payloads across LiveKit data channel. Frontend animates floating emojis ascending from participant tile using CSS keyframe animations.",
                "prerequisites": "Active meeting call with connected peer.",
                "browser_steps": [
                    ("Step 1", "Open Reactions Bar", "Click smiley reaction icon in meeting control bar."),
                    ("Step 2", "Click Reaction", "Click 'Clap' or 'Heart' emoji."),
                    ("Step 3", "Observe Floating Animation", "Observe floating emoji bubbles rising above video tile."),
                    ("Step 4", "Raise Hand", "Click 'Raise Hand' button in reactions menu."),
                    ("Step 5", "Verify Hand Icon", "Verify raised hand badge displays in corner of participant tile with chime sound."),
                    ("Step 6", "Lower Hand", "Click 'Lower Hand' to dismiss indicator.")
                ],
                "expected_ui": "Smooth 60fps ascending floating particle animation. Raised hand displays persistent yellow badge with gentle ping audio notification.",
                "expected_network": "LiveKit DataChannel packet: {'type': 'reaction', 'emoji': 'thumbs_up'} or {'type': 'hand_raise', 'state': true}.",
                "expected_db": "Zero database writes (purely ephemeral in-memory WebRTC signaling).",
                "edge_cases": "Rapid spam-clicking reactions is client-rate-limited to 3 animations per 2 seconds to prevent visual clutter."
            },
            {
                "id": "MEET-09",
                "title": "Secure Session Recording, Cloud Transcoding & Playback",
                "role": "Mentor (Organizer)",
                "url": "https://stage.getpromentor.com/sessions/:id/room",
                "endpoints": "POST /api/v1/meetings/:id/recordings/start, POST /api/v1/meetings/:id/recordings/stop",
                "business_logic": "Allows mentors (with mentee consent) to record sessions for asynchronous review, storing encrypted recordings in secure cloud storage accessible only to meeting participants.",
                "architecture": "Invokes LiveKit Egress service to capture composite room audio/video stream. Egress streams to S3-compatible storage. Backend generates pre-signed URLs with 4-hour expiration for streaming playback.",
                "prerequisites": "Confirmed session in progress. Mentee must have accepted recording consent during booking.",
                "browser_steps": [
                    ("Step 1", "Initiate Recording", "Mentor clicks 'Record Session' button in meeting menu."),
                    ("Step 2", "Confirm Consent Prompt", "Mentee receives popup: 'The mentor has started recording. Do you consent?' Mentee clicks 'I Consent'."),
                    ("Step 3", "Verify Recording Badge", "Verify red pulsing 'REC' badge appears in top left corner of both screens."),
                    ("Step 4", "Stop Recording", "Mentor clicks 'Stop Recording' or ends meeting."),
                    ("Step 5", "Navigate to History", "Go to /mentee/sessions/:id after 5 minutes."),
                    ("Step 6", "Play Recording", "Click 'Watch Session Recording' and verify video player streams recording.")
                ],
                "expected_ui": "Red pulsing recording indicator with active duration timer. Post-meeting page renders responsive video player with playback speed controls (1x, 1.25x, 1.5x, 2x).",
                "expected_network": "POST /api/v1/meetings/:id/recordings/start returns HTTP 200 with {'egress_id': '...'}. Video playback streams from pre-signed S3 URL.",
                "expected_db": "Table 'recordings': row inserted with session_id, s3_key, duration_seconds, status='ready', file_size_bytes.",
                "edge_cases": "If mentee declines recording consent modal, recording does not start and mentor receives toast: 'Recording was declined by participant'."
            }
        ]
    }
    chapters.append(ch4)
    
    # ─── CHAPTER 5: Messaging, Direct Communication & Notifications (10 features) ───
    ch5 = {
        "id": 5,
        "title": "In-App Messaging, Direct Chat & WebSocket Feeds",
        "desc": "Real-time 1-on-1 direct messaging, rich markdown text, file attachments, read receipts, typing indicators, conversation search, channel pinning, and WebSocket connection resilience.",
        "features": [
            {
                "id": "MSG-01",
                "title": "Direct 1-on-1 Real-Time Chat Channels",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "GET /api/v1/messages/channels, POST /api/v1/messages/channels/:id/messages",
                "business_logic": "Provides persistent direct messaging channels between mentees and mentors who have had or scheduled sessions, enabling asynchronous coaching and pre-session preparation.",
                "architecture": "Channels represented in 'chat_channels' table. Messages stored in 'chat_messages' table. Real-time delivery orchestrated via Go WebSocket hub with Redis pub/sub broadcasting to multi-node backend instances.",
                "prerequisites": "Logged-in user with at least one active mentor/mentee connection.",
                "browser_steps": [
                    ("Step 1", "Open Messages App", "Navigate to https://stage.getpromentor.com/messages."),
                    ("Step 2", "Select Contact", "Click mentor name 'Dr. Elena Rostova' in conversations sidebar."),
                    ("Step 3", "Type Message", "Click message input box and type 'Hello Dr. Rostova, looking forward to our session!'."),
                    ("Step 4", "Send Message", "Press Enter key to dispatch message."),
                    ("Step 5", "Verify Message Bubble", "Observe sent message appear on right side of chat viewport with blue bubble.")
                ],
                "expected_ui": "Sidebar highlights active conversation with unread counts. Message displays timestamp and checkmark status. Smooth auto-scroll to bottom of conversation feed.",
                "expected_network": "WebSocket frame: {'action': 'send_message', 'channel_id': 'uuid', 'content': '...'}. Fallback: POST /api/v1/messages/channels/:id/messages -> HTTP 201.",
                "expected_db": "Table 'chat_messages': row created with id, channel_id, sender_id, content, created_at. Table 'chat_channels': last_message_at updated.",
                "edge_cases": "Sending message to a user who has blocked you returns HTTP 403 Forbidden with inline notice 'You cannot send messages to this user'."
            },
            {
                "id": "MSG-02",
                "title": "Rich Text Formatting, Code Blocks & Markdown in Chat",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "Client-side markdown parser (DOMPurify + Marked)",
                "business_logic": "Enables technical mentors and mentees to communicate effectively using formatted bold/italics, bulleted lists, inline code spans, and syntax-highlighted code blocks.",
                "architecture": "Message content stored as raw UTF-8 markdown text. Rendered on client using secure markdown pipeline with DOMPurify sanitization preventing HTML injection or script execution.",
                "prerequisites": "Active conversation open in chat view.",
                "browser_steps": [
                    ("Step 1", "Type Markdown", "In chat input, type: 'Here is the command:\n```bash\ngo test -race ./...\n```\nLet me know if it passes.'"),
                    ("Step 2", "Send Message", "Press Ctrl+Enter or click Send."),
                    ("Step 3", "Verify Rendered Code Block", "Verify message displays dark monospace code block with copy button.")
                ],
                "expected_ui": "Code block renders with dark background, syntax colors, line numbers, and 'Copy Code' icon button in top right corner.",
                "expected_network": "WebSocket frame payload carries raw text string with markdown tags.",
                "expected_db": "Table 'chat_messages': content column stores raw markdown text safely escaped.",
                "edge_cases": "Pasting malicious script tags like `<script>alert('xss')</script>` is completely stripped by DOMPurify and rendered as harmless text."
            },
            {
                "id": "MSG-03",
                "title": "Secure File Attachments & Asset Previews",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "POST /api/v1/messages/upload, GET /api/v1/messages/attachments/:id",
                "business_logic": "Allows participants to share resumes, code files, slide decks, and images directly in chat channels with virus scanning and automated thumbnail generation.",
                "architecture": "Multipart upload parsed by backend. Verifies file extension and MIME magic bytes against whitelist (PDF, PNG, JPG, ZIP, TXT). Uploads to cloud bucket with UUID key. Issues secure time-limited download URLs.",
                "prerequisites": "Active chat channel with test file (resume.pdf, <10MB).",
                "browser_steps": [
                    ("Step 1", "Click Attachment Icon", "Click paperclip icon beside chat input."),
                    ("Step 2", "Select File", "Select 'sample_resume.pdf' from system file chooser."),
                    ("Step 3", "Inspect File Preview Card", "Observe attachment staging pill above input box with file size and remove 'X'."),
                    ("Step 4", "Send with Caption", "Type 'Here is my updated resume for review' and press Enter."),
                    ("Step 5", "Verify Attachment Card", "Observe attachment card in feed with PDF icon, filename, file size, and 'Download' button.")
                ],
                "expected_ui": "File upload progress bar. Rendered attachment card displays document thumbnail or icon and file size (e.g. '2.4 MB').",
                "expected_network": "POST /api/v1/messages/upload (multipart) returns HTTP 201 with {'attachment_id': 'uuid', 'file_url': '...', 'mime_type': 'application/pdf'}.",
                "expected_db": "Table 'chat_attachments': row inserted with message_id, filename, file_size_bytes, mime_type, storage_path.",
                "edge_cases": "Uploading prohibited executable (.exe, .sh, .bat) fails validation with HTTP 400: 'Executable file types are prohibited for security'."
            },
            {
                "id": "MSG-04",
                "title": "Read Receipts, Delivery Status & Ephemeral Typing Indicators",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "WebSocket events: 'typing', 'message_read'",
                "business_logic": "Provides conversational transparency with single check (sent), double check (delivered), and blue double check (read), plus animated dots when the other user is typing.",
                "architecture": "Debounced typing event (300ms) dispatched over WebSocket to Redis pub/sub channel. Channel subscribers receive ephemeral typing event with 3-second auto-expiration. When chat window gains focus and scrolls message into view, 'read' event updates database.",
                "prerequisites": "Two browser sessions open in parallel with active mutual chat channel.",
                "browser_steps": [
                    ("Step 1", "Begin Typing in Session A", "In Browser A, start typing in chat input without pressing Enter."),
                    ("Step 2", "Observe Typing in Session B", "In Browser B, observe animated 'Dr. Elena is typing...' indicator at bottom of chat."),
                    ("Step 3", "Send Message in Session A", "Press Enter in Browser A. Observe single grey checkmark (sent)."),
                    ("Step 4", "Deliver to Session B", "Message arrives in Browser B. Checkmark in Browser A transitions to double grey checks (delivered)."),
                    ("Step 5", "Focus Session B", "Focus message window in Browser B. Checkmarks in Browser A turn bright blue (read).")
                ],
                "expected_ui": "Three bouncing typing dots animation. Checkmarks transition seamlessly: single check -> double grey check -> double blue check.",
                "expected_network": "WebSocket frame: {'type': 'read_receipt', 'message_id': 'uuid', 'channel_id': 'uuid'}.",
                "expected_db": "Table 'chat_messages': read_at timestamp updated from NULL to NOW().",
                "edge_cases": "If user stops typing for 3 seconds, typing indicator automatically fades out without requiring explicit keyup cancellation."
            },
            {
                "id": "MSG-05",
                "title": "Message Search, Thread Filtering & History Pagination",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "GET /api/v1/messages/search?q=..., GET /api/v1/messages/channels/:id?cursor=...",
                "business_logic": "Enables users to quickly locate historical advice, links, and action items across months of mentorship messages via full-text search and infinite scrolling pagination.",
                "architecture": "Chat messages indexed with PostgreSQL full-text search (tsvector and GIN index) or trigram similarity. Pagination uses cursor-based indexing on created_at and id to prevent offset performance degradation.",
                "prerequisites": "Chat channel with at least 50 historical messages.",
                "browser_steps": [
                    ("Step 1", "Open Search Bar", "Click magnifying glass icon at top of conversation header."),
                    ("Step 2", "Enter Search Query", "Type 'architecture' in search input and press Enter."),
                    ("Step 3", "Review Search Results", "Observe list of matching message excerpts with highlighted matching keywords."),
                    ("Step 4", "Jump to Message", "Click a search result item."),
                    ("Step 5", "Verify Viewport Jump", "Verify chat feed scrolls automatically to historical date with matching message flashing yellow.")
                ],
                "expected_ui": "Search drawer opens showing match count. Scrolling up dynamically fetches older messages with smooth non-jumping scroll anchor.",
                "expected_network": "GET /api/v1/messages/search?q=architecture returns HTTP 200 with matching items. GET /channels/:id?cursor=... loads 30 older records.",
                "expected_db": "PostgreSQL query: WHERE to_tsvector('english', content) @@ plainto_tsquery('english', 'architecture') ORDER BY created_at DESC.",
                "edge_cases": "Searching with special regex characters (+, *, ?) properly sanitized against SQL/RegEx injection."
            },
            {
                "id": "MSG-06",
                "title": "Message Muting, Channel Pinning & Archiving",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "PUT /api/v1/messages/channels/:id/preferences",
                "business_logic": "Gives users control over conversation organization by allowing them to pin frequent mentors to the top, mute noisy notification channels, or archive completed engagements.",
                "architecture": "Channel user preferences stored in 'chat_channel_members' table with boolean flags (is_pinned, is_muted, is_archived) unique to each participant.",
                "prerequisites": "Multiple active conversations in messages sidebar.",
                "browser_steps": [
                    ("Step 1", "Open Context Menu", "Right-click or click three-dots menu on a conversation item."),
                    ("Step 2", "Pin Conversation", "Click 'Pin to Top'. Observe conversation moves to 'Pinned' section at top of sidebar."),
                    ("Step 3", "Mute Notifications", "Open menu again and select 'Mute Notifications' -> 'Until I unmute'."),
                    ("Step 4", "Verify Mute Icon", "Verify bell-with-slash icon appears next to conversation name."),
                    ("Step 5", "Archive Conversation", "Select 'Archive Conversation'. Conversation moves out of main view into 'Archived' tab.")
                ],
                "expected_ui": "Pinned conversations display persistent pushpin badge. Muted channels suppress sound and desktop push alerts.",
                "expected_network": "PUT /api/v1/messages/channels/:id/preferences with {'is_pinned': true, 'is_muted': true} returns HTTP 200.",
                "expected_db": "Table 'chat_channel_members': is_pinned=true, is_muted=true updated for user_id and channel_id.",
                "edge_cases": "Receiving a new message in an archived channel automatically un-archives it and moves it back to active feed."
            },
            {
                "id": "MSG-07",
                "title": "In-Chat Video Call Direct Quick-Launch",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "POST /api/v1/meetings/instant, GET /api/v1/meetings/active",
                "business_logic": "Enables an active chat pair to launch an ad-hoc instant video coaching huddle without navigating away to the calendar booking interface.",
                "architecture": "Creates an ad-hoc session entity with type='instant', creates LiveKit room, and dispatches an interactive video invitation card into the chat channel.",
                "prerequisites": "Active conversation open with online participant.",
                "browser_steps": [
                    ("Step 1", "Click Video Icon", "Click video camera icon in top right header of chat window."),
                    ("Step 2", "Confirm Instant Call", "Click 'Start Instant Meeting' in confirmation popover."),
                    ("Step 3", "Observe Chat Card", "Observe rich card posted into chat feed: 'Dr. Elena started an instant meeting' with 'Join Now' button."),
                    ("Step 4", "Click Join", "Click 'Join Now' to open meeting room in a new tab or overlay modal.")
                ],
                "expected_ui": "Interactive call card renders with ringing pulse animation, participant avatars, and prominent green 'Join Call' button.",
                "expected_network": "POST /api/v1/meetings/instant returns HTTP 201 with session UUID and room access token.",
                "expected_db": "Table 'sessions': row created with type='instant', status='active', start_time=NOW().",
                "edge_cases": "If receiver does not join within 5 minutes, call card automatically expires and status updates to 'Missed Call'."
            },
            {
                "id": "MSG-08",
                "title": "Mentorship Session Prep Prompts & Agenda Checklist",
                "role": "Mentee or Mentor",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "GET /api/v1/sessions/:id/agenda, PUT /api/v1/sessions/:id/agenda",
                "business_logic": "Facilitates high-impact sessions by displaying an interactive preparation widget in chat 24 hours prior to a call, prompting the mentee to define 3 target questions and share links.",
                "architecture": "Agenda items stored in 'session_agendas' table as JSON array of checklist items. Synchronized across chat participants via WebSocket updates.",
                "prerequisites": "Confirmed session scheduled within the next 48 hours.",
                "browser_steps": [
                    ("Step 1", "Inspect Prep Banner", "Open chat with mentor. Observe top banner: 'Upcoming Session in 24h: Prepare Agenda'."),
                    ("Step 2", "Click Expand Agenda", "Click 'View Agenda Checklist' button in banner."),
                    ("Step 3", "Add Discussion Topic", "Type 'Review Kubernetes deployment YAML and ingress security' and click 'Add'."),
                    ("Step 4", "Attach Repository Link", "Enter GitHub PR link in the resource field."),
                    ("Step 5", "Save Agenda", "Click 'Share with Mentor'.")
                ],
                "expected_ui": "Expandable drawer with interactive checkboxes, topic counters, and collaborative notes area.",
                "expected_network": "PUT /api/v1/sessions/:id/agenda with {'topics': [...]} returns HTTP 200.",
                "expected_db": "Table 'session_agendas': row updated with topics_json, updated_at=NOW().",
                "edge_cases": "Adding more than 10 agenda items shows advice warning: 'To ensure a focused 60-minute session, aim for 3-5 key topics'."
            },
            {
                "id": "MSG-09",
                "title": "Message Reporting & Harassment Moderation Flags",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "POST /api/v1/messages/:id/report",
                "business_logic": "Safeguards platform trust and safety by empowering users to report abusive, inappropriate, or spam messages directly to trust & safety administrators.",
                "architecture": "Submits report record to 'moderation_reports' table, captures cryptographic hash of the reported message and surrounding 5 context messages, and alerts admin moderation queue.",
                "prerequisites": "Active chat conversation containing a test message to report.",
                "browser_steps": [
                    ("Step 1", "Open Message Options", "Hover over message bubble and click three-dots menu icon."),
                    ("Step 2", "Select Report", "Click 'Report Message' from menu."),
                    ("Step 3", "Select Reason", "Choose 'Harassment or Inappropriate Behavior' from radio options."),
                    ("Step 4", "Provide Details", "Type optional context in textarea: 'User made unsolicited offensive remarks.'"),
                    ("Step 5", "Submit Report", "Click 'Submit Report' button.")
                ],
                "expected_ui": "Confirmation modal with privacy assurance: 'The other user will not be notified that you reported this message.' Green toast: 'Report submitted for review.'",
                "expected_network": "POST /api/v1/messages/:id/report with {'reason': 'harassment', 'details': '...'} returns HTTP 201 Created.",
                "expected_db": "Table 'moderation_reports': row inserted with reporter_id, message_id, reason, status='pending_review'.",
                "edge_cases": "Submitting multiple duplicate reports on the same message is prevented with toast: 'You have already reported this message'."
            },
            {
                "id": "MSG-10",
                "title": "WebSocket Connection Resilience & Offline Message Queuing",
                "role": "Authenticated User",
                "url": "https://stage.getpromentor.com/messages",
                "endpoints": "WebSocket /ws/messages, client IndexedDB queue",
                "business_logic": "Ensures seamless messaging even during intermittent Wi-Fi drops or elevator disconnects by queuing outbound messages in local browser storage and re-transmitting upon reconnection.",
                "architecture": "Angular ChatService manages WebSocket heartbeat ping/pong every 30s. If disconnected, messages are stored in client IndexedDB with status='pending'. Exponential backoff reconnection re-establishes socket and drains pending queue in FIFO order.",
                "prerequisites": "Active chat window with DevTools Network tab open.",
                "browser_steps": [
                    ("Step 1", "Simulate Offline Mode", "In Chrome DevTools, open Network tab and set throttling to 'Offline'."),
                    ("Step 2", "Observe Offline Banner", "Notice top banner appears: 'Connection lost. Reconnecting...'."),
                    ("Step 3", "Send Outbound Message", "Type 'Testing offline resilience' and press Enter."),
                    ("Step 4", "Inspect Queued State", "Observe message renders with clock icon indicating 'Pending dispatch'."),
                    ("Step 5", "Restore Network", "Toggle DevTools back to 'No throttling' (Online)."),
                    ("Step 6", "Verify Automatic Reconnection", "Observe socket reconnects, queued message dispatches automatically, and clock icon turns into checkmark.")
                ],
                "expected_ui": "Amber 'Reconnecting' bar at top. Message appears slightly translucent with spinning sync clock icon until online.",
                "expected_network": "WebSocket close event -> reconnect loop with 1s, 2s, 4s exponential backoff. Once open, queued messages sent immediately.",
                "expected_db": "Table 'chat_messages': row created with accurate server timestamp upon delivery.",
                "edge_cases": "Closing browser tab while messages are queued preserves pending messages in IndexedDB, which resume dispatch on next visit."
            }
        ]
    }
    chapters.append(ch5)
    
    # ─── CHAPTER 6: Payments, Billing & Escrow Management (10 features) ───
    ch6 = {
        "id": 6,
        "title": "Payments, Billing & Escrow Management",
        "desc": "Stripe payment processing, immutable double-entry ledger architecture, escrow fund holding, platform take-rate calculations, recurring subscriptions, multi-currency conversion, and dunning management.",
        "features": [
            {
                "id": "PAY-01",
                "title": "Stripe Checkout Integration with Saved Payment Methods",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/checkout/:booking_id",
                "endpoints": "POST /api/v1/payments/create-intent, POST /api/v1/payments/confirm",
                "business_logic": "Enables mentees to pay for coaching sessions securely via credit/debit card, Apple Pay, or Google Pay, with support for securely saving payment cards for 1-click future bookings.",
                "architecture": "Integrates Stripe Elements and PaymentIntents API. Backend creates Stripe Customer and PaymentIntent with capture_method='manual' or immediate capture. No cardholder data ever touches ProMentor servers (PCI-DSS SAQ-A compliance).",
                "prerequisites": "Selected session slot ready for checkout. Test Stripe card credentials available.",
                "browser_steps": [
                    ("Step 1", "Navigate to Checkout", "Select mentor slot and proceed to checkout page."),
                    ("Step 2", "Review Order Summary", "Verify mentor name, session duration (60m), date, and total price ($150.00)."),
                    ("Step 3", "Enter Card Details", "In Stripe Elements iframe, enter test card '4242 4242 4242 4242', MM/YY '12/28', CVC '123'."),
                    ("Step 4", "Save Card Option", "Check 'Save card for future mentorship sessions'."),
                    ("Step 5", "Submit Payment", "Click 'Pay $150.00' button."),
                    ("Step 6", "Verify Confirmation", "Observe redirect to /booking-confirmed/:id with green checkmark animation.")
                ],
                "expected_ui": "Stripe iframe loads smoothly with brand styling. Button displays loading spinner while processing. Confirmation screen shows receipt number and calendar add buttons.",
                "expected_network": "POST /api/v1/payments/create-intent returns client_secret. Stripe SDK communicates directly with api.stripe.com. Webhook payment_intent.succeeded received.",
                "expected_db": "Table 'payments': row inserted with stripe_payment_intent_id, amount_cents=15000, status='succeeded'. Table 'user_payment_methods': card token saved.",
                "edge_cases": "Declined card (e.g. 4002 test card) renders clear inline error: 'Your card was declined. Please try another payment method'."
            },
            {
                "id": "PAY-02",
                "title": "Double-Entry Cryptographic Ledger Architecture",
                "role": "Financial Engine / System",
                "url": "https://stage.getpromentor.com/mentee/billing/history",
                "endpoints": "Internal ledger service, GET /api/v1/ledger/user-entries",
                "business_logic": "Enforces financial integrity across all platform transactions using GAAP-compliant double-entry bookkeeping, guaranteeing that every debit is matched by an equal and opposite credit.",
                "architecture": "Immutable ledger tables: 'ledger_accounts', 'ledger_transactions', and 'ledger_entries'. Every booking creates balanced entries: Debit Mentee Receivable, Credit Escrow Liability. Entries are append-only; mistakes require reversing transactions.",
                "prerequisites": "Completed session payment transaction.",
                "browser_steps": [
                    ("Step 1", "Navigate to Billing History", "Go to Profile Settings -> Billing & Invoices."),
                    ("Step 2", "Locate Transaction", "Find recent booking transaction row in history table."),
                    ("Step 3", "Click Transaction Details", "Click 'View Breakdown' modal link."),
                    ("Step 4", "Inspect Ledger Audit Data", "Verify transaction ID, ledger entry timestamp, and zero balance discrepancy indicator.")
                ],
                "expected_ui": "Clean transactional table with date, description, amount, receipt PDF link, and status badge 'Settled in Escrow'.",
                "expected_network": "GET /api/v1/ledger/user-entries returns HTTP 200 with list of debit/credit records.",
                "expected_db": "Table 'ledger_entries': Two rows inserted per transaction. Sum of amounts for transaction_id strictly equals 0.",
                "edge_cases": "System ledger worker runs integrity check every 5 minutes. Any non-zero transaction balance alerts engineering on PagerDuty immediately."
            },
            {
                "id": "PAY-03",
                "title": "Escrow Fund Hold & Timelock Verification",
                "role": "Financial Engine / System",
                "url": "https://stage.getpromentor.com/mentor/earnings",
                "endpoints": "GET /api/v1/escrow/holds/:session_id",
                "business_logic": "Protects both mentees and mentors by holding session fees in a secure escrow account until the scheduled session concludes satisfactorily, preventing upfront fraud.",
                "architecture": "Upon successful checkout, funds enter 'escrow_holds' table with status='held'. A cron worker checks for sessions completed > 24 hours without disputes and auto-releases escrow to the mentor's payable balance.",
                "prerequisites": "Paid upcoming session that has not yet taken place.",
                "browser_steps": [
                    ("Step 1", "Open Mentor Earnings", "Log in as Mentor and go to https://stage.getpromentor.com/mentor/earnings."),
                    ("Step 2", "Inspect Escrow Balance", "Look at 'Pending Escrow (Upcoming Sessions)' KPI card."),
                    ("Step 3", "View Pending Table", "Locate upcoming session row showing 'Funds Held in Escrow'."),
                    ("Step 4", "Inspect Release Policy", "Hover over info icon: 'Funds released 24 hours after mutual session completion sign-off'.")
                ],
                "expected_ui": "Pending earnings displayed distinctly from available payout balance. Escrow badge colored in calm amber.",
                "expected_network": "GET /api/v1/mentor/earnings/summary returns {'available_cents': 45000, 'escrow_cents': 15000, 'currency': 'USD'}.",
                "expected_db": "Table 'escrow_holds': row status='held', release_scheduled_at = session_end + 24 hours.",
                "edge_cases": "If mentee opens a dispute before the release window expires, escrow hold is locked with status='disputed' preventing automated payout."
            },
            {
                "id": "PAY-04",
                "title": "Mentor Service Fee Deductions & Platform Take-Rate Calculation",
                "role": "Financial Engine / System",
                "url": "https://stage.getpromentor.com/mentor/earnings",
                "endpoints": "GET /api/v1/mentor/earnings/statements",
                "business_logic": "Calculates and deducts the platform commission (take-rate, e.g. 15%) from the gross booking fee, allocating the net 85% to the mentor's earnings ledger.",
                "architecture": "Configurable commission tiers in 'commission_tiers' table. Formula: Net Mentor Fee = Gross Amount * (1 - Platform Rate). Ledger logs separate entries for Mentor Payable and Platform Revenue.",
                "prerequisites": "Session completed and settled.",
                "browser_steps": [
                    ("Step 1", "Open Earnings Statement", "Go to Mentor Dashboard -> Earnings -> Statements."),
                    ("Step 2", "Select Session Statement", "Click 'Statement #ST-1049' for $150.00 session."),
                    ("Step 3", "Inspect Itemization", "Verify Gross Booking: $150.00, Platform Fee (15%): -$22.50, Net Mentor Earnings: $127.50."),
                    ("Step 4", "Download Statement", "Click 'Download Statement PDF'.")
                ],
                "expected_ui": "Itemized financial statement table showing gross, platform fee deduction, and net credited amount.",
                "expected_network": "GET /api/v1/mentor/earnings/statements/:id returns HTTP 200 with itemized JSON breakdown.",
                "expected_db": "Table 'financial_ledger': Entry 1: Debit Escrow $150.00; Entry 2: Credit Mentor Balance $127.50; Entry 3: Credit Platform Revenue $22.50.",
                "edge_cases": "Special promotional partner mentors with 0% introductory take-rate have platform fee overridden to $0.00."
            },
            {
                "id": "PAY-05",
                "title": "Mentorship Subscription Plans & Auto-Renewals",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/mentors/:id/plans",
                "endpoints": "POST /api/v1/subscriptions/create, GET /api/v1/subscriptions/me",
                "business_logic": "Enables long-term mentorship via recurring monthly plans (e.g. 4 sessions/month + unlimited asynchronous chat) with automated billing and rollover controls.",
                "architecture": "Integrates Stripe Subscriptions. Creates customer subscription with recurring billing interval. Generates recurring monthly session entitlement credits in 'subscription_credits' table.",
                "prerequisites": "Mentor who has enabled recurring monthly mentorship packages.",
                "browser_steps": [
                    ("Step 1", "View Mentor Plans", "Navigate to mentor profile and click 'Monthly Mentorship' tab."),
                    ("Step 2", "Select Tier", "Choose 'Accelerate Plan ($400/month)' including 4 sessions."),
                    ("Step 3", "Review Terms", "Inspect billing date, renewal terms, and cancellation policy."),
                    ("Step 4", "Confirm Subscription", "Click 'Subscribe to Monthly Coaching' and enter payment details."),
                    ("Step 5", "Verify Active Status", "Observe dashboard shows 'Active Subscription - 4 Sessions Remaining this Month'.")
                ],
                "expected_ui": "Subscription tier comparison matrix. Active subscription card shows renewal date, remaining monthly session credits, and 'Manage Plan' button.",
                "expected_network": "POST /api/v1/subscriptions/create with plan_id returns HTTP 201 with Stripe subscription details.",
                "expected_db": "Table 'user_subscriptions': row inserted with stripe_subscription_id, status='active', current_period_end.",
                "edge_cases": "Unused session credits can rollover to the next month up to a maximum cap of 8 credits."
            },
            {
                "id": "PAY-06",
                "title": "Multi-Currency Support & Live FX Conversion",
                "role": "All Users",
                "url": "https://stage.getpromentor.com/mentors",
                "endpoints": "GET /api/v1/currency/rates, PUT /api/v1/users/me/currency",
                "business_logic": "Displays mentor pricing and processes checkouts in the mentee's local currency (USD, EUR, GBP, CAD, AUD, JPY), eliminating foreign transaction surprises.",
                "architecture": "Daily exchange rates cached in Redis from ECB/OpenExchangeRates. Base currency stored in USD cents. Prices dynamically converted with small 1% spread protection for FX volatility.",
                "prerequisites": "User browsing mentor directory from non-USD locale.",
                "browser_steps": [
                    ("Step 1", "Locate Currency Selector", "Click currency switcher in top header (shows 'USD $')."),
                    ("Step 2", "Select Currency", "Choose 'EUR €' from dropdown menu."),
                    ("Step 3", "Verify Price Updates", "Observe all mentor card prices instantly convert to Euros (e.g. €138/hr)."),
                    ("Step 4", "Proceed to Checkout", "Click Book Session and verify checkout summary charges in EUR.")
                ],
                "expected_ui": "Currency symbols and localized decimal formats update across all price tags seamlessly without full page reload.",
                "expected_network": "GET /api/v1/currency/rates returns HTTP 200 with currency matrix. PUT /api/v1/users/me/currency saves preference.",
                "expected_db": "Table 'users': preferred_currency='EUR'. Table 'payments': charged_currency='EUR', exchange_rate_applied=0.92.",
                "edge_cases": "If external FX rate API is unreachable, system utilizes latest cached rates and logs warning without blocking checkout."
            },
            {
                "id": "PAY-07",
                "title": "Promo Codes, Referral Credits & Discount Application",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/checkout/:booking_id",
                "endpoints": "POST /api/v1/promos/validate, POST /api/v1/promos/apply",
                "business_logic": "Allows mentees to redeem promotional discount codes or referral credits during checkout, calculating percentage or fixed-amount discounts before charging.",
                "architecture": "Promo rules stored in 'promotions' table (max_uses, expiration, min_spend, discount_type). Deducts discount from gross amount while guaranteeing mentor still receives full net payout if platform-sponsored.",
                "prerequisites": "Active session booking at checkout step with valid code 'LAUNCH20'.",
                "browser_steps": [
                    ("Step 1", "Open Promo Code Section", "On checkout summary, click 'Have a promo code?'."),
                    ("Step 2", "Input Promo Code", "Type 'LAUNCH20' into code input box."),
                    ("Step 3", "Click Apply", "Click 'Apply Code' button."),
                    ("Step 4", "Verify Discount", "Observe summary updates: 'Promo (LAUNCH20 - 20% Off): -$30.00'. Total updates to $120.00."),
                    ("Step 5", "Remove Code", "Click 'Remove' link to verify total reverts to $150.00.")
                ],
                "expected_ui": "Green success badge displays discount amount. Total price strikes through original amount and displays discounted total.",
                "expected_network": "POST /api/v1/promos/validate with {'code': 'LAUNCH20', 'amount': 15000} returns HTTP 200 with {'discount_amount': 3000, 'valid': true}.",
                "expected_db": "Table 'promo_redemptions': row inserted with promo_id, user_id, booking_id, discount_amount_cents=3000.",
                "edge_cases": "Entering an expired promo code displays red error: 'This promotional code expired on November 15, 2026'."
            },
            {
                "id": "PAY-08",
                "title": "Automated PDF Invoice Generation & Receipt Downloads",
                "role": "Authenticated Mentee",
                "url": "https://stage.getpromentor.com/mentee/billing/invoices",
                "endpoints": "GET /api/v1/invoices/:id/pdf, GET /api/v1/invoices/my",
                "business_logic": "Provides mentees and corporate sponsors with professional, tax-compliant PDF invoices containing itemized session dates, mentor credentials, VAT/tax IDs, and payment methods.",
                "architecture": "Invoice generator renders PDF with Go/wkhtmltopdf or ReportLab. Cached in cloud storage with immutable SHA-256 hash. Invoices are stamped with unique serial numbers (INV-2026-XXXX).",
                "prerequisites": "Paid session with settled invoice.",
                "browser_steps": [
                    ("Step 1", "Navigate to Invoices", "Go to Profile -> Billing & Invoices -> Invoices tab."),
                    ("Step 2", "Locate Invoice Row", "Find invoice row for recent session."),
                    ("Step 3", "Click Download", "Click 'Download PDF' icon button."),
                    ("Step 4", "Inspect PDF Receipt", "Open downloaded PDF. Verify ProMentor logo, company address, VAT number, line items, and paid stamp.")
                ],
                "expected_ui": "Invoice table with invoice number, date, amount, status pill 'Paid', and direct download action.",
                "expected_network": "GET /api/v1/invoices/:id/pdf returns HTTP 200 with Content-Type: application/pdf and Content-Disposition: attachment.",
                "expected_db": "Table 'invoices': row with invoice_number, pdf_storage_path, subtotal_cents, tax_cents, total_cents.",
                "edge_cases": "Users can input custom business tax ID / corporate address in billing settings, which automatically updates future invoices."
            },
            {
                "id": "PAY-09",
                "title": "Failed Payment Recovery, Dunning & Grace Periods",
                "role": "Mentee / Financial Engine",
                "url": "https://stage.getpromentor.com/mentee/billing",
                "endpoints": "POST /api/v1/billing/retry-payment, Webhook stripe.invoice.payment_failed",
                "business_logic": "Manages failed subscription charges gracefully through automated smart retries, email alerts, in-app banners, and a 3-day grace period before subscription cancellation.",
                "architecture": "Stripe webhook handles invoice.payment_failed. Sets subscription status to 'past_due'. Schedules retries via Stripe Smart Retries. Triggers transactional dunning emails via outbox worker.",
                "prerequisites": "Subscription account with expired or declined test card.",
                "browser_steps": [
                    ("Step 1", "Log In During Past-Due", "Log into mentee account with past-due subscription."),
                    ("Step 2", "Observe Warning Banner", "Notice persistent red alert banner across top of screen: 'Payment failed for your monthly mentorship. Please update card.'"),
                    ("Step 3", "Click Update Payment", "Click 'Update Card' in banner."),
                    ("Step 4", "Enter New Card", "Input valid card details and click 'Update & Retry Payment'."),
                    ("Step 5", "Verify Resolution", "Observe banner clears, status returns to 'Active', and toast displays: 'Payment successful!'.")
                ],
                "expected_ui": "Prominent dunning banner with countdown timer: 'Grace period ends in 2 days'. Clean payment update modal.",
                "expected_network": "POST /api/v1/billing/retry-payment returns HTTP 200 with {'status': 'active'}.",
                "expected_db": "Table 'user_subscriptions': status transitions from 'past_due' to 'active'. Table 'audit_logs': payment_recovered event logged.",
                "edge_cases": "If payment is not recovered within 3 days, subscription transitions to 'canceled' and session booking credits are revoked."
            },
            {
                "id": "PAY-10",
                "title": "Mentee Wallet Balance, Credits & Gift Cards",
                "role": "Mentee",
                "url": "https://stage.getpromentor.com/mentee/wallet",
                "endpoints": "GET /api/v1/wallet/balance, POST /api/v1/wallet/redeem-giftcard",
                "business_logic": "Allows mentees to maintain a platform prepaid wallet balance, redeem gift cards purchased by friends or corporate programs, and apply wallet credits at checkout.",
                "architecture": "Wallet records stored in 'user_wallets' and 'wallet_transactions' tables. At checkout, wallet credits can be applied first; remaining balance is routed to credit card.",
                "prerequisites": "User with a 16-character gift card code 'GIFT-2026-MNT-50'.",
                "browser_steps": [
                    ("Step 1", "Open Wallet Page", "Go to https://stage.getpromentor.com/mentee/wallet."),
                    ("Step 2", "Check Balance", "Observe current balance: '$0.00'."),
                    ("Step 3", "Click Redeem Gift Card", "Click 'Redeem Gift Card' button."),
                    ("Step 4", "Enter Code", "Type 'GIFT-2026-MNT-50' into code input."),
                    ("Step 5", "Submit Redemption", "Click 'Redeem Code'."),
                    ("Step 6", "Verify Updated Balance", "Observe balance increments to '$50.00' with celebration confetti animation.")
                ],
                "expected_ui": "Card displaying current wallet balance with large typography. Transaction list shows credited amount with date.",
                "expected_network": "POST /api/v1/wallet/redeem-giftcard returns HTTP 200 with {'new_balance_cents': 5000, 'amount_credited': 5000}.",
                "expected_db": "Table 'user_wallets': balance_cents updated from 0 to 5000. Table 'gift_cards': marked redeemed=true, redeemed_by_user_id set.",
                "edge_cases": "Submitting an invalid or already-redeemed gift card displays error: 'This gift card code is invalid or has already been used'."
            }
        ]
    }
    chapters.append(ch6)
    
    print("Chapters 1 to 6 built successfully.")
    return chapters

if __name__ == "__main__":
    chs = build_full_catalog()
    print(f"Total chapters: {len(chs)}")
    total_f = sum(len(c['features']) for c in chs)
    print(f"Total features so far: {total_f}")
