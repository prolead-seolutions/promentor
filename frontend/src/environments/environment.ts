const isBrowser = typeof window !== 'undefined';
const wsProtocol = isBrowser && window.location.protocol === 'https:' ? 'wss:' : 'ws:';
const wsHost = isBrowser ? (window.location.port === '4200' ? 'localhost:8080' : window.location.host) : 'localhost:8080';

export const environment = {
  production: false,
  apiUrl: 'http://localhost:8080/api/v1',
  wsUrl: `${wsProtocol}//${wsHost}/api/v1`,
  proleadMeetUrl: 'http://localhost:45731',
  proleadMeetApiUrl: 'http://localhost:8085/api/v1'
};
