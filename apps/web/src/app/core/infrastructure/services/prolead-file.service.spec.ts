import { TestBed } from '@angular/core/testing';
import { HttpEventType, HttpHandler, HttpRequest, HttpResponse } from '@angular/common/http';
import { provideHttpClient } from '@angular/common/http';
import { firstValueFrom, of } from 'rxjs';
import { ProleadFileService } from './prolead-file.service';
import { environment } from '@env/environment';

describe('ProleadFileService', () => {
  let service: ProleadFileService;
  let capturedRequests: HttpRequest<unknown>[];

  beforeEach(() => {
    capturedRequests = [];

    const mockHandler: HttpHandler = {
      handle: (req: HttpRequest<unknown>) => {
        capturedRequests.push(req);
        return of(
          new HttpResponse({
            status: 201,
            body: {
              data: {
                attachment_url: '/uploads/test-doc.pdf',
                attachment_type: 'application/pdf',
                filename: 'test-doc.pdf',
                size_bytes: 128
              }
            }
          })
        );
      }
    };

    TestBed.configureTestingModule({
      providers: [
        provideHttpClient(),
        { provide: HttpHandler, useValue: mockHandler },
        ProleadFileService
      ]
    });

    service = TestBed.inject(ProleadFileService);
  });

  it('uploads via backend API without client-side storage API keys', async () => {
    const file = new Blob(['hello'], { type: 'text/plain' });
    const result = await firstValueFrom(service.upload(file, 'uploads/hello.txt'));

    expect(capturedRequests.length).toBe(1);
    const req = capturedRequests[0];
    expect(req.url).toBe(`${environment.apiUrl}/messages/attachment`);
    expect(req.headers.has('X-API-Key')).toBe(false);
    expect(req.headers.has('Authorization')).toBe(false);
    expect(result.downloadUrl).toBe('/uploads/test-doc.pdf');
    expect(result.name).toBe('test-doc.pdf');
  });

  it('rejects direct client-side file deletion', async () => {
    await expect(firstValueFrom(service.delete('uploads/hello.txt'))).rejects.toThrow(
      /Direct client-side file deletion is disabled/
    );
  });
});
