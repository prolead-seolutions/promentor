const isBrowser = typeof window !== 'undefined';
const wsProtocol = isBrowser && window.location.protocol === 'https:' ? 'wss:' : 'ws:';
const wsHost = isBrowser ? window.location.host : 'localhost:8080';

export const environment = {
  production: true,
  apiUrl: '/api/v1',
  wsUrl: `${wsProtocol}//${wsHost}/api/v1`,
  proleadMeetUrl: typeof window !== 'undefined' ? `${window.location.protocol}//meet.${window.location.host}` : 'https://meet.promentor.internal',
  proleadMeetApiUrl: typeof window !== 'undefined' ? `${window.location.protocol}//meet-api.${window.location.host}/api/v1` : 'https://meet-api.promentor.internal/api/v1',
  proleadFileUrl: typeof window !== 'undefined' ? `${window.location.protocol}//file.${window.location.host}` : 'https://file.promentor.internal',
  proleadFileApiKey: 'gostore-master-secret-key',
  proleadLoggerUrl: typeof window !== 'undefined' ? `${window.location.protocol}//logger.${window.location.host}` : 'https://logger.promentor.internal',
  proleadLoggerApiKey: 'pl_live_50f1b95e52d7ce62d06a17c61be46fd1'
};
