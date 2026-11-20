import type { ImageMetadata } from 'astro';
import miki from '../assets/members/miki.webp';
import orion from '../assets/members/orion.webp';
import rukiruki from '../assets/members/rukiruki.webp';
import suuTenka from '../assets/members/suu-tenka.webp';
import yura from '../assets/members/yura.webp';

export interface Member {
  /** URL に使う名前。/members/<slug>/ */
  slug: string;
  name: string;
  /** 二つ名(四字熟語) */
  title: string;
  /** 自己紹介。未定なら空のまま */
  profile?: string;
  /** メンバーカラー(仮)。カードや個別ページの差し色に使う */
  color: string;
  image: ImageMetadata;
  youtube?: string;
  x?: string;
}

// 並び順がそのまま一覧の並びになる。
export const MEMBERS: Member[] = [
  {
    slug: 'miki',
    name: '紬華ミキ',
    title: '明月之珠',
    color: '#e0453a',
    image: miki,
    youtube: 'https://www.youtube.com/@mikichandesu',
    x: 'https://x.com/mikichanLV1',
  },
  {
    slug: 'yura',
    name: '珠恋狗ゆら',
    title: '氷姿雪魄',
    color: '#f29bb5',
    image: yura,
    youtube: 'https://youtube.com/@mikoinu_yura',
    x: 'https://x.com/Mikoinyu',
  },
  {
    slug: 'suu-tenka',
    name: '四天花',
    title: '四華開嶺',
    color: '#3fbf9f',
    image: suuTenka,
    youtube: 'https://youtube.com/@四天花',
    x: 'https://x.com/suu_tenka',
  },
  {
    slug: 'orion',
    name: 'orion',
    title: '景星鳳凰',
    color: '#35b8c4',
    image: orion,
    youtube: 'https://youtube.com/@orion8052',
    x: 'https://x.com/orion_niconico',
  },
  {
    slug: 'rukiruki',
    name: 'るきるき',
    title: '天宇地廬',
    color: '#b08d6e',
    image: rukiruki,
    youtube: 'https://youtube.com/@rukiruki_Ch',
    x: 'https://x.com/rukiruki_Ch',
  },
];

// トップの整列の並び。左から順。
export const HERO_ORDER = ['yura', 'suu-tenka', 'miki', 'rukiruki', 'orion'];
