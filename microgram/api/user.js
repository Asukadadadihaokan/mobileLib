import request from './request'
export function userInfo() {
  return request(
    `/user/userinfo`,
    'GET',
    {}
  );
}
export function updateUsername(username) {
  return request(
    '/user/username',
    'PUT',
    {
      "username": username 
    }
  )
}