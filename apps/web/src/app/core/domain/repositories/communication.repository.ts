import { Observable } from 'rxjs';
import { ChatMessage, VideoRoomCredentials, VideoCallMetrics } from '../models/communication.model';

export abstract class CommunicationRepository {
  abstract getHistory(peerId: string): Observable<ChatMessage[]>;
  abstract sendMessage(peerId: string, content: string): Observable<ChatMessage>;
  abstract addReaction(messageId: string, emoji: string): Observable<{ success: boolean }>;
  abstract removeReaction(messageId: string, emoji: string): Observable<{ success: boolean }>;
  abstract markAsRead(peerId: string): Observable<{ success: boolean }>;
  abstract searchHistory(peerId: string, query: string): Observable<ChatMessage[]>;
  abstract uploadAttachment(file: File): Observable<{ fileUrl: string; fileType: string }>;
  abstract getVideoRoomCredentials(sessionId: string): Observable<VideoRoomCredentials>;
  abstract getVideoCallMetrics(sessionId: string): Observable<VideoCallMetrics>;
}
