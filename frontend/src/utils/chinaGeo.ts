// 省名归一化:版图染色的 key 必须与 china-provinces.json 的短名一致。
// 后端 ip-api(lang=zh-CN)返回「浙江」这类无后缀省名,GeoJSON 里是「浙江省」,
// 两边都过一遍本函数即可对齐。

const PROVINCE_SUFFIXES = ['维吾尔自治区', '回族自治区', '壮族自治区', '特别行政区', '自治区', '省', '市']

export function normalizeProvince(name: string): string {
  const n = (name || '').trim()
  for (const suffix of PROVINCE_SUFFIXES) {
    if (n.endsWith(suffix) && n.length > suffix.length) {
      return n.slice(0, n.length - suffix.length)
    }
  }
  return n
}
