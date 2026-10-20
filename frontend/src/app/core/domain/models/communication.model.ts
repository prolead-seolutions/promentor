export interface ChatMessage {
  id: string;
  senderId: string;
  receiverId: string;
  content: string;
  timestamp: string;
  isRead: boolean;
  attachmentUrl?: string;
  attachmentType?: 'image' | 'pdf' | 'audio' | 'code';
  reactions?: { [emoji: string]: string[] }; // emoji -> list of user IDs
}

export interface MessageReactionRequest {
  messageId: string;
  emoji: string;
}

export interface VideoRoomCredentials {
  sessionId: string;
  roomName: string;
  token: string;
  serverUrl: string;
}
