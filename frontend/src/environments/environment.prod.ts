const isBrowser = typeof window !== 'undefined';
const wsProtocol = isBrowser && window.location.protocol === 'https:' ? 'wss:' : 'ws:';
const wsHost = isBrowser ? window.location.host : 'localhost:8080';

export const environment = {
  production: true,
  apiUrl: '/api/v1',
  wsUrl: `${wsProtocol}//${wsHost}/api/v1`,
  proleadMeetUrl: typeof window !== 'undefined' ? `${window.location.protocol}//meet.${window.location.host}` : 'https://meet.promentor.internal'
};
