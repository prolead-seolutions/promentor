const isBrowser = typeof window !== 'undefined';
const wsProtocol = isBrowser && window.location.protocol === 'https:' ? 'wss:' : 'ws:';
const wsHost = isBrowser ? window.location.host : 'api.getpromentor.com';

export const environment = {
  production: true,
  apiUrl: '/api/v1',
  apiBaseUrl: '/api/v1',
  wsUrl: `${wsProtocol}//${wsHost}/api/v1`,
  proleadMeetUrl: 'https://meet.proleadsolutions.co',
  proleadMeetApiUrl: 'https://meet.proleadsolutions.co/api/v1',
  proleadFileUrl: 'https://file.getpromentor.com',
  proleadFileApiKey: 'gostore-master-secret-key',
  proleadLoggerUrl: 'https://logger.getpromentor.com',
  proleadLoggerApiKey: 'pl_live_50f1b95e52d7ce62d06a17c61be46fd1'
};
