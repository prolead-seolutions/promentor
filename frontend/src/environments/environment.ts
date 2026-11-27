const isBrowser = typeof window !== 'undefined';
const wsProtocol = isBrowser && window.location.protocol === 'https:' ? 'wss:' : 'ws:';
const wsHost = isBrowser ? (window.location.port === '4200' ? 'localhost:8080' : window.location.host) : 'localhost:8080';

export const environment = {
  production: false,
  apiUrl: 'http://localhost:8080/api/v1',
  wsUrl: `${wsProtocol}//${wsHost}/api/v1`,
  proleadMeetUrl: 'http://localhost:45731',
  proleadMeetApiUrl: 'http://localhost:8085/api/v1',
  proleadFileUrl: 'http://localhost:8088',
  proleadFileApiKey: 'gostore-master-secret-key',
  proleadLoggerUrl: 'http://localhost:8090',
  proleadLoggerApiKey: 'pl_live_50f1b95e52d7ce62d06a17c61be46fd1'
};
