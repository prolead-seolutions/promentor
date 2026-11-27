import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpHeaders, HttpEventType, HttpRequest } from '@angular/common/http';
import { Observable, map, filter } from 'rxjs';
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

@Injectable({
  providedIn: 'root'
})
export class ProleadFileService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = environment.proleadFileUrl || 'http://localhost:8088';
  private readonly apiKey = environment.proleadFileApiKey || 'gostore-master-secret-key';

  /**
   * Upload a File or Blob directly to Prolead File (https://github.com/Neighbor-Services/prolead-file-source)
   */
  upload(file: File | Blob, objectPath: string, bucket = 'default'): Observable<ProleadFileUploadResult> {
    const formData = new FormData();
    const filename = file instanceof File ? file.name : 'upload.bin';
    formData.append('file', file, filename);
    formData.append('path', objectPath);

    const headers = new HttpHeaders({
      'Authorization': `Bearer ${this.apiKey}`,
      'X-API-Key': this.apiKey
    });

    const endpoint = `${this.baseUrl}/v0/b/${encodeURIComponent(bucket)}/o`;

    return this.http.post<ProleadFileUploadResult>(endpoint, formData, { headers }).pipe(
      map(res => {
        if (res.downloadUrl && res.downloadUrl.startsWith('/')) {
          res.downloadUrl = `${this.baseUrl}${res.downloadUrl}`;
        }
        return res;
      })
    );
  }

  /**
   * Upload with reactive percentage progress reporting
   */
  uploadWithProgress(file: File | Blob, objectPath: string, bucket = 'default'): Observable<UploadProgressEvent> {
    const formData = new FormData();
    const filename = file instanceof File ? file.name : 'upload.bin';
    formData.append('file', file, filename);
    formData.append('path', objectPath);

    const headers = new HttpHeaders({
      'Authorization': `Bearer ${this.apiKey}`,
      'X-API-Key': this.apiKey
    });

    const endpoint = `${this.baseUrl}/v0/b/${encodeURIComponent(bucket)}/o`;
    const req = new HttpRequest('POST', endpoint, formData, {
      headers,
      reportProgress: true
    });

    return this.http.request(req).pipe(
      filter(event => event.type === HttpEventType.UploadProgress || event.type === HttpEventType.Response),
      map(event => {
        if (event.type === HttpEventType.UploadProgress) {
          const total = event.total || 1;
          const progress = Math.round((100 * event.loaded) / total);
          return { status: 'uploading' as const, progress };
        } else if (event.type === HttpEventType.Response) {
          const res = event.body as ProleadFileUploadResult;
          if (res?.downloadUrl && res.downloadUrl.startsWith('/')) {
            res.downloadUrl = `${this.baseUrl}${res.downloadUrl}`;
          }
          return { status: 'completed' as const, progress: 100, result: res };
        }
        return { status: 'uploading' as const, progress: 0 };
      })
    );
  }

  /**
   * Remove an object from Prolead File storage
   */
  delete(objectPath: string, bucket = 'default'): Observable<any> {
    const endpoint = `${this.baseUrl}/api/v1/b/${encodeURIComponent(bucket)}/o/${encodeURIComponent(objectPath)}`;
    const headers = new HttpHeaders({
      'Authorization': `Bearer ${this.apiKey}`,
      'X-API-Key': this.apiKey
    });
    return this.http.delete(endpoint, { headers });
  }
}
