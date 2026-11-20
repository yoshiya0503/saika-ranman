// 推しコメの集計。サーバーの集計 API ができるまでの、表示確認用のサンプル。
// 名前はすべて架空。API ができたらこのファイルは消し、同じ形のデータを API から受け取る。

export interface OshiRound {
  /** 第何節か */
  round: number;
  /** その節に推しコメしてくれた人の表示名 */
  names: string[];
}

export interface OshiSupporter {
  name: string;
  /** 推しコメした節の数 */
  count: number;
}

export interface OshiSummary {
  rounds: OshiRound[];
  /** 推しコメした節が多い順の上位 */
  top: OshiSupporter[];
}

const SAMPLE_NAMES = Array.from({ length: 36 }, (_, i) => `サンプルリスナー${String(i + 1).padStart(2, '0')}`);

const sampleRounds: OshiRound[] = [1, 2, 3].map((round) => ({
  round,
  // 節ごとに少しずつ顔ぶれを変える
  names: SAMPLE_NAMES.filter((_, i) => (i + round) % (round + 1) !== 0),
}));

function countByName(rounds: OshiRound[]): OshiSupporter[] {
  const counts = new Map<string, number>();
  for (const { names } of rounds) {
    for (const name of names) counts.set(name, (counts.get(name) ?? 0) + 1);
  }
  return [...counts].map(([name, count]) => ({ name, count })).sort((a, b) => b.count - a.count);
}

export const OSHI_SAMPLE: OshiSummary = {
  rounds: sampleRounds,
  top: countByName(sampleRounds).slice(0, 10),
};
