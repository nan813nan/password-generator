"use strict";

/**
 * 密码强度分析器 - 多维度科学评分。
 * 维度：长度(25%) + 字符多样性(30%) + 熵值(30%) + 模式惩罚(15%)
 */

// 常见弱密码
const COMMON = new Set([
  "password", "123456", "12345678", "qwerty", "abc123", "monkey",
  "1234567", "letmein", "trustno1", "dragon", "baseball", "iloveyou",
  "master", "sunshine", "ashley", "bailey", "shadow", "123123",
  "654321", "superman", "qazwsx", "michael", "football", "admin",
  "welcome", "1234567890", "000000", "111111", "666666", "888888",
  "test", "guest", "root",
]);

// 键盘模式
const KEYBOARD = [
  "qwerty", "qwertz", "azerty", "asdfgh", "zxcvbn",
  "1qaz", "2wsx", "3edc", "4rfv", "qaz", "wsx", "edc", "rfv",
];

//-------- 字符类型分类 --------

function isUpper(c) { return c >= "A" && c <= "Z"; }
function isLower(c) { return c >= "a" && c <= "z"; }
function isDigit(c) { return c >= "0" && c <= "9"; }
function isSymbol(c) {
  return !isUpper(c) && !isLower(c) && !isDigit(c) && c !== " ";
}

//-------- 各维度分析 --------

function scoreLength(len) {
  if (len < 6) return len * 5;
  if (len < 8) return 30 + (len - 6) * 10;
  if (len < 12) return 40 + (len - 8) * 10;
  if (len < 16) return 70 + (len - 12) * 5;
  if (len < 20) return 85 + (len - 16) * 3;
  return 100;
}

function analyzeDiversity(chars) {
  const ct = { upper: 0, lower: 0, digit: 0, symbol: 0 };
  for (const c of chars) {
    if (isUpper(c)) ct.upper++;
    else if (isLower(c)) ct.lower++;
    else if (isDigit(c)) ct.digit++;
    else ct.symbol++;
  }

  let types = 0;
  if (ct.upper) types++;
  if (ct.lower) types++;
  if (ct.digit) types++;
  if (ct.symbol) types++;

  let score = types * 25;

  // 分布均匀性加分
  const total = chars.length;
  if (total > 0 && types >= 2) {
    let balanced = true;
    if (ct.upper && ct.upper / total < 0.15) balanced = false;
    if (ct.lower && ct.lower / total < 0.15) balanced = false;
    if (balanced && score < 90) score += 10;
  }

  return { score, ct, types };
}

function hasRepeated(str, n) {
  let consecutive = 1;
  for (let i = 1; i < str.length; i++) {
    if (str[i] === str[i - 1]) {
      consecutive++;
      if (consecutive >= n) return true;
    } else {
      consecutive = 1;
    }
  }
  return false;
}

function hasSequential(str, len) {
  const codes = [...str].map(c => c.charCodeAt(0));
  for (let i = 0; i <= codes.length - len; i++) {
    let asc = true, desc = true;
    for (let j = 1; j < len; j++) {
      if (codes[i + j] !== codes[i + j - 1] + 1) asc = false;
      if (codes[i + j] !== codes[i + j - 1] - 1) desc = false;
    }
    if (asc || desc) return true;
  }
  return false;
}

function hasKeyboard(lower) {
  return KEYBOARD.some(p => lower.includes(p));
}

function isCommon(lower) {
  return COMMON.has(lower);
}

function allSameType(str) {
  if (str.length <= 1) return false;
  function cat(c) {
    if (isUpper(c)) return 1;
    if (isLower(c)) return 2;
    if (isDigit(c)) return 3;
    return 4;
  }
  const first = cat(str[0]);
  return [...str].every(c => cat(c) === first);
}

function analyzePatterns(str) {
  let penalty = 0;
  const lower = str.toLowerCase();

  if (hasRepeated(str, 3)) penalty -= 20;
  else if (hasRepeated(str, 2)) penalty -= 10;

  if (hasSequential(lower, 3)) penalty -= 20;
  if (hasKeyboard(lower)) penalty -= 25;
  if (isCommon(lower)) penalty -= 40;
  if (allSameType(str)) penalty -= 30;

  return penalty;
}

function entropyScore(chars, ct) {
  let poolSize = 0;
  if (ct.upper) poolSize += 26;
  if (ct.lower) poolSize += 26;
  if (ct.digit) poolSize += 10;
  if (ct.symbol) poolSize += 32;
  if (poolSize === 0) poolSize = 26;

  const entropy = chars.length * Math.log2(poolSize);

  if (entropy >= 128) return 100;
  if (entropy >= 100) return 85 + (entropy - 100) * 0.5;
  if (entropy >= 80) return 70 + (entropy - 80) * 0.75;
  if (entropy >= 60) return 50 + (entropy - 60) * 1.0;
  if (entropy >= 40) return 30 + (entropy - 40) * 1.0;
  if (entropy >= 20) return 10 + (entropy - 20) * 1.0;
  return entropy * 0.5;
}

//-------- 公开接口 --------

function getLevel(score) {
  if (score >= 80) return "极强";
  if (score >= 60) return "强";
  if (score >= 40) return "中";
  if (score >= 20) return "弱";
  return "极弱";
}

function suggest(str, chars, ct, score) {
  if (score >= 80) return [];

  const result = [];

  if (chars.length < 12) {
    result.push("建议将密码长度增加到至少12个字符");
  } else if (chars.length < 16 && score < 70) {
    result.push("增加密码长度可以提高安全性");
  }

  if (!ct.upper) result.push("添加大写字母 (A-Z)");
  if (!ct.lower) result.push("添加小写字母 (a-z)");
  if (!ct.digit) result.push("添加数字 (0-9)");
  if (!ct.symbol) result.push("添加特殊符号 (如 !@#$%^&*)");

  const lower = str.toLowerCase();
  if (hasRepeated(str, 3)) result.push("避免使用连续重复的字符（如 aaa）");
  if (hasSequential(lower, 3)) result.push("避免使用连续递增或递减的字符序列（如 abc、123）");
  if (hasKeyboard(lower)) result.push("避免使用键盘布局模式（如 qwerty）");

  return [...new Set(result)]; // 去重
}

function analyze(password) {
  if (!password) {
    return { score: 0, level: "极弱", entropy: 0, suggestions: ["请输入密码"] };
  }

  const chars = [...password];
  const lenScore = scoreLength(chars.length);
  const { score: divScore, ct } = analyzeDiversity(chars);
  const patPenalty = analyzePatterns(password);
  const entScore = entropyScore(chars, ct);

  let score = lenScore * 0.25 + divScore * 0.30 + entScore * 0.30 + patPenalty * 0.15;
  score = Math.max(0, Math.min(100, Math.round(score)));

  let poolSize = 0;
  if (ct.upper) poolSize += 26;
  if (ct.lower) poolSize += 26;
  if (ct.digit) poolSize += 10;
  if (ct.symbol) poolSize += 32;
  if (poolSize === 0) poolSize = 26;
  const entropy = chars.length * Math.log2(poolSize);

  return {
    score,
    level: getLevel(score),
    entropy: Math.round(entropy * 10) / 10,
    suggestions: suggest(password, chars, ct, score),
  };
}

module.exports = { analyze };
