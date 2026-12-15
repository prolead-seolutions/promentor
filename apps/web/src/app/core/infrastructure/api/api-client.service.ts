import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpHeaders, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../../environments/environment';

export interface RequestOptions {
  headers?: HttpHeaders | { [header: string]: string | string[] };
  params?: HttpParams | { [param: string]: string | number | boolean | readonly (string | number | boolean)[] };
  withCredentials?: boolean;
  responseType?: 'json' | 'blob' | 'text' | 'arraybuffer';
}

@Injectable({ providedIn: 'root' })
export class ApiClient {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = environment.apiUrl;

  private getDefaultHeaders(isFormData = false): { [header: string]: string } {
    const headers: { [header: string]: string } = {
      'Accept': 'application/json'
    };
    if (!isFormData) {
      headers['Content-Type'] = 'application/json';
    }
    return headers;
  }

  get<T>(endpoint: string, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(false), ...(options?.headers as any) });
    return this.http.get(url, { withCredentials: true, ...options, headers } as any) as Observable<T>;
  }

  post<T>(endpoint: string, body: any = {}, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(isFormData), ...(options?.headers as any) });
    return this.http.post(url, body, { withCredentials: true, ...options, headers } as any) as Observable<T>;
  }

  put<T>(endpoint: string, body: any = {}, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(isFormData), ...(options?.headers as any) });
    return this.http.put(url, body, { withCredentials: true, ...options, headers } as any) as Observable<T>;
  }

  patch<T>(endpoint: string, body: any = {}, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(isFormData), ...(options?.headers as any) });
    return this.http.patch(url, body, { withCredentials: true, ...options, headers } as any) as Observable<T>;
  }

  delete<T>(endpoint: string, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(false), ...(options?.headers as any) });
    return this.http.delete(url, { withCredentials: true, ...options, headers } as any) as Observable<T>;
  }
}
