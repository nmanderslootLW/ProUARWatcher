import { provideHttpClient, withInterceptors } from '@angular/common/http';
import { ApplicationConfig, provideBrowserGlobalErrorListeners } from '@angular/core';
import { definePreset } from '@primeuix/themes';
import Aura from '@primeuix/themes/aura';
import { createSparkPreset } from '@liquidware/spark-ui';
import { MessageService } from 'primeng/api';
import { providePrimeNG } from 'primeng/config';
import { PRIMEUI_LICENSE } from './core/primeui-license';
import { sessionInterceptor } from './core/session.interceptor';

// spark-ui ships the preset definition and takes our PrimeNG (Spark Standards 2.0.0, as SessionLab does).
const SparkPreset = createSparkPreset(definePreset, Aura);

export const appConfig: ApplicationConfig = {
  providers: [
    provideBrowserGlobalErrorListeners(),
    provideHttpClient(withInterceptors([sessionInterceptor])),
    MessageService,
    providePrimeNG({
      license: PRIMEUI_LICENSE,
      theme: {
        preset: SparkPreset,
        options: {
          darkModeSelector: '[data-theme="dark"]',
          cssLayer: { name: 'primeng', order: 'theme, base, primeng' },
        },
      },
      ripple: false, // Spark motion is fades only
    }),
  ],
};
