export function channelLabel(ch) {
  switch ((ch || '').toUpperCase()) {
    case 'LIVE':
      return 'Live'
    case 'VIDEO':
      return 'Vídeo'
    case 'SHOWCASE':
      return 'Vitrine'
    case 'SHOPEE':
      return 'Shopee'
    case 'TIKTOK':
      return 'TikTok'
    case 'NINI':
      return 'Nini'
    case 'INSTAGRAM':
      return 'Instagram'
    default:
      return ch || 'Live'
  }
}
