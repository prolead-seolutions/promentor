import { Injectable, inject } from '@angular/core';
import { Observable, map } from 'rxjs';
import { CommunicationRepository } from '../../domain/repositories/communication.repository';
import { ChatMessage, VideoRoomCredentials, VideoCallMetrics } from '../../domain/models/communication.model';
import { ApiClient } from '../api/api-client.service';

@Injectable({ providedIn: 'root' })
export class ApiCommunicationRepository extends CommunicationRepository {
  private readonly api = inject(ApiClient);

  getHistory(peerId: string): Observable<ChatMessage[]> {
    return this.api.get<any[]>(`/messages/${peerId}`).pipe(
      map(list => (Array.isArray(list) ? list : []).map(m => ({
        id: m.id || '',
        senderId: m.sender_id || m.senderId || '',
        receiverId: m.receiver_id || m.receiverId || '',
        content: m.content || '',
        timestamp: typeof m.created_at === 'string' ? m.created_at : (m.timestamp || new Date().toISOString()),
        isRead: m.read ?? m.isRead ?? false,
        attachmentUrl: m.attachment_url || m.attachmentUrl,
        attachmentType: m.attachment_type || m.attachmentType
      })))
    );
  }

  sendMessage(peerId: string, content: string): Observable<ChatMessage> {
    return this.api.post<any>('/messages', { peerId, receiver_id: peerId, content }).pipe(
      map(m => ({
        id: m.id || 'msg_' + Date.now(),
        senderId: m.sender_id || m.senderId || '',
        receiverId: m.receiver_id || m.receiverId || peerId,
        content: m.content || content,
        timestamp: typeof m.created_at === 'string' ? m.created_at : new Date().toISOString(),
        isRead: false,
        attachmentUrl: m.attachment_url,
        attachmentType: m.attachment_type
      }))
    );
  }

  addReaction(messageId: string, emoji: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/messages/reactions/${messageId}`, { emoji });
  }

  removeReaction(messageId: string, emoji: string): Observable<{ success: boolean }> {
    return this.api.delete<{ success: boolean }>(`/messages/reactions/${messageId}/${emoji}`);
  }

  markAsRead(peerId: string): Observable<{ success: boolean }> {
    return this.api.post<{ success: boolean }>(`/messages/${peerId}/read`, {});
  }

  searchHistory(peerId: string, query: string): Observable<ChatMessage[]> {
    return this.api.get<ChatMessage[]>(`/messages/${peerId}/search`, { params: { query } });
  }

  uploadAttachment(file: File): Observable<{ fileUrl: string; fileType: string }> {
    const formData = new FormData();
    formData.append('file', file);
    formData.append('attachment', file);
    return this.api.post<any>('/messages/attachment', formData).pipe(
      map(res => ({
        fileUrl: res?.attachment_url || res?.fileUrl || '',
        fileType: res?.attachment_type || res?.fileType || ''
      }))
    );
  }

  getVideoRoomCredentials(sessionId: string): Observable<VideoRoomCredentials> {
    return this.api.get<VideoRoomCredentials>(`/video/room/${sessionId}`);
  }

  getVideoCallMetrics(sessionId: string): Observable<VideoCallMetrics> {
    return this.api.get<VideoCallMetrics>(`/video/room/${sessionId}/duration`);
  }
}
