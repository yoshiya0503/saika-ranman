import type { ImageMetadata } from 'astro';
import miki from '../assets/members/miki.webp';
import orion from '../assets/members/orion.webp';
import rukiruki from '../assets/members/rukiruki.webp';
import shitenka from '../assets/members/shitenka.webp';
import yura from '../assets/members/yura.webp';

export interface Member {
  /** URL に使う名前。/members/<slug>/ */
  slug: string;
  name: string;
  /** 一言キャッチ。未定なら空のまま */
  catchphrase?: string;
  /** 自己紹介。未定なら空のまま */
  profile?: string;
  /** メンバーカラー(仮)。カードや個別ページの差し色に使う */
  color: string;
  image: ImageMetadata;
  youtube?: string;
  x?: string;
}

// 並び順がそのまま一覧とトップの並びになる。
export const MEMBERS: Member[] = [
  { slug: 'yura', name: '珠恋狗ゆら', color: '#f29bb5', image: yura },
  { slug: 'shitenka', name: '四天花', color: '#3fbf9f', image: shitenka },
  { slug: 'miki', name: '紬華ミキ', color: '#e0453a', image: miki },
  { slug: 'rukiruki', name: 'るきるき', color: '#b08d6e', image: rukiruki },
  { slug: 'orion', name: 'orion', color: '#35b8c4', image: orion },
];
