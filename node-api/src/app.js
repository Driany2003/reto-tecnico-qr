import express from 'express';
import { calculateStatistics, ValidationError } from './statistics.js';

export function createApp() {
  const app = express();
  app.disable('x-powered-by');
  app.use(express.json({ limit: '1mb' }));

  app.get('/health', (_request, response) => response.json({ status: 'ok' }));
  app.post('/api/statistics', (request, response) => {
    if (!request.is('application/json')) {
      return response.status(415).json({ error: 'Content-Type must be application/json' });
    }
    return response.json(calculateStatistics(request.body));
  });
  app.use((_request, response) => response.status(404).json({ error: 'route not found' }));
  app.use((error, _request, response, _next) => {
    if (error instanceof ValidationError) {
      return response.status(400).json({ error: error.message });
    }
    if (error.type === 'entity.parse.failed') {
      return response.status(400).json({ error: 'body must contain valid JSON' });
    }
    if (error.status === 413) {
      return response.status(413).json({ error: 'request body is too large' });
    }
    if (error.status === 415) {
      return response.status(415).json({ error: 'unsupported encoding or charset' });
    }
    console.error(error);
    return response.status(500).json({ error: 'internal server error' });
  });
  return app;
}
