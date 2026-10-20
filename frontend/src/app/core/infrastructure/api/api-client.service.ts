import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpHeaders, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';
import { environment } from '../../../../environments/environment';

export interface RequestOptions {
  headers?: HttpHeaders | { [header: string]: string | string[] };
  params?: HttpParams | { [param: string]: string | number | boolean | readonly (string | number | boolean)[] };
  withCredentials?: boolean;
  responseType?: 'json';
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
    return this.http.get<T>(url, { ...options, headers });
  }

  post<T>(endpoint: string, body: any = {}, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(isFormData), ...(options?.headers as any) });
    return this.http.post<T>(url, body, { ...options, headers });
  }

  put<T>(endpoint: string, body: any = {}, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(isFormData), ...(options?.headers as any) });
    return this.http.put<T>(url, body, { ...options, headers });
  }

  patch<T>(endpoint: string, body: any = {}, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const isFormData = typeof FormData !== 'undefined' && body instanceof FormData;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(isFormData), ...(options?.headers as any) });
    return this.http.patch<T>(url, body, { ...options, headers });
  }

  delete<T>(endpoint: string, options?: RequestOptions): Observable<T> {
    const url = endpoint.startsWith('http') ? endpoint : `${this.baseUrl}${endpoint.startsWith('/') ? '' : '/'}${endpoint}`;
    const headers = new HttpHeaders({ ...this.getDefaultHeaders(false), ...(options?.headers as any) });
    return this.http.delete<T>(url, { ...options, headers });
  }
}
