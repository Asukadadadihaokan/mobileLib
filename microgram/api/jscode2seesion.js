import request from './request'

export function jscode2session(code) {
  return request(
    '/login',
   'GET',
    {
      js_code: code,
    },
  )
}