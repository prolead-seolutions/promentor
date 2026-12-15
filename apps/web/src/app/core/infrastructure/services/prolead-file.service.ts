import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpEventType, HttpRequest } from '@angular/common/http';
import { Observable, map, filter, throwError } from 'rxjs';
import { environment } from '@env/environment';

export interface ProleadFileUploadResult {
  id: string;
  bucket: string;
  path: string;
  name: string;
  size: number;
  contentType: string;
  downloadToken: string;
  downloadUrl: string;
}

export interface UploadProgressEvent {
  status: 'uploading' | 'completed';
  progress: number;
  result?: ProleadFileUploadResult;
}

interface BackendAttachmentPayload {
  attachment_url?: string;
  attachment_type?: string;
  filename?: string;
  size_bytes?: number;
  data?: {
    attachment_url?: string;
    attachment_type?: string;
    filename?: string;
    size_bytes?: number;
  };
}

@Injectable({
  providedIn: 'root'
})
export class ProleadFileService {
  private readonly http = inject(HttpClient);
  private readonly uploadEndpoint = `${environment.apiUrl}/messages/attachment`;

  /**
   * Upload a File or Blob through the authenticated ProMentor backend storage proxy.
   * Storage credentials remain strictly server-side.
   */
  upload(file: File | Blob, objectPath: string, bucket = 'default'): Observable<ProleadFileUploadResult> {
    const formData = new FormData();
    const filename = file instanceof File ? file.name : 'upload.bin';
    formData.append('file', file, filename);
    formData.append('path', objectPath);

    return this.http.post<BackendAttachmentPayload>(this.uploadEndpoint, formData).pipe(
      map(res => this.mapUploadResult(res, objectPath, bucket, filename))
    );
  }

  /**
   * Upload with reactive percentage progress reporting through the authenticated backend proxy.
   */
  uploadWithProgress(file: File | Blob, objectPath: string, bucket = 'default'): Observable<UploadProgressEvent> {
    const formData = new FormData();
    const filename = file instanceof File ? file.name : 'upload.bin';
    formData.append('file', file, filename);
    formData.append('path', objectPath);

    const req = new HttpRequest('POST', this.uploadEndpoint, formData, {
      reportProgress: true
    });

    return this.http.request<BackendAttachmentPayload>(req).pipe(
      filter(event => event.type === HttpEventType.UploadProgress || event.type === HttpEventType.Response),
      map(event => {
        if (event.type === HttpEventType.UploadProgress) {
          const total = event.total || 1;
          const progress = Math.round((100 * event.loaded) / total);
          return { status: 'uploading' as const, progress };
        } else if (event.type === HttpEventType.Response) {
          const result = this.mapUploadResult(event.body ?? {}, objectPath, bucket, filename);
          return { status: 'completed' as const, progress: 100, result };
        }
        return { status: 'uploading' as const, progress: 0 };
      })
    );
  }

  /**
   * Direct client-side storage deletion is disabled so storage master keys never ship to browsers.
   */
  delete(_objectPath: string, _bucket = 'default'): Observable<never> {
    return throwError(() => new Error('Direct client-side file deletion is disabled; use backend resource endpoints.'));
  }

  private mapUploadResult(
    res: BackendAttachmentPayload,
    objectPath: string,
    bucket: string,
    fallbackName: string
  ): ProleadFileUploadResult {
    const payload = res.data ?? res;
    const downloadUrl = payload.attachment_url ?? '';
    return {
      id: objectPath || downloadUrl,
      bucket,
      path: objectPath,
      name: payload.filename ?? fallbackName,
      size: payload.size_bytes ?? 0,
      contentType: payload.attachment_type ?? 'application/octet-stream',
      downloadToken: '',
      downloadUrl
    };
  }
}
