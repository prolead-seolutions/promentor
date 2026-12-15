const isBrowser = typeof window !== 'undefined';
const wsProtocol = isBrowser && window.location.protocol === 'https:' ? 'wss:' : 'ws:';
const wsHost = isBrowser ? window.location.host : 'api.getpromentor.com';

export const environment = {
  production: true,
  apiUrl: '/api/v1',
  apiBaseUrl: '/api/v1',
  wsUrl: `${wsProtocol}//${wsHost}/api/v1`,
  proleadMeetUrl: 'https://meet.proleadsolutions.co',
  proleadMeetApiUrl: 'https://meet.proleadsolutions.co/api/v1'
};
