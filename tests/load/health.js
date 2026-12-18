import http from 'k6/http'
import { check } from 'k6'

export const options = {
  vus: 2,
  iterations: 20,
  thresholds: { checks: ['rate==1'] },
}

export default function () {
  const response = http.get('http://catalog:8081/health/ready')
  check(response, { 'ready': r => r.status === 200 })
}
