import { HttpErrorResponse, HttpInterceptorFn } from '@angular/common/http';
import { catchError, throwError } from 'rxjs';

/** The API needs this viewer start's token (internal/view/session.go). The page never handles it: a browser tab holds
 * it as an HttpOnly cookie (set by the start link), the ARWatcher-Viewer window's proxy adds it as a header. Changing
 * calls carry X-ARW-Action. On 401 "session" (the viewer was restarted) the page reloads and shows how to start again. */
export const sessionInterceptor: HttpInterceptorFn = (req, next) => {
  const r = req.method === 'GET' ? req : req.clone({ setHeaders: { 'X-ARW-Action': '1' } });
  return next(r).pipe(
    catchError((e: unknown) => {
      if (e instanceof HttpErrorResponse && e.status === 401 && e.error?.code === 'session' && req.url.startsWith('/api/')) {
        location.reload();
      }
      return throwError(() => e);
    }),
  );
};
