"use strict";

/**
 * 密码生成器 - 使用 crypto.randomBytes 确保密码学安全性。
 */
const crypto = require("crypto");

// 字符集定义
const UPPER = "ABCDEFGHIJKLMNOPQRSTUVWXYZ";
const LOWER = "abcdefghijklmnopqrstuvwxyz";
const DIGITS = "0123456789";
const SYMBOLS = "!@#$%^&*()_+-=[]{}|;:,.<>?~";
const AMBIGUOUS = "0O1lI";

/**
 * 过滤易混淆字符
 */
function filterAmbiguous(chars, exclude) {
  if (!exclude) return chars;
  const set = new Set(AMBIGUOUS);
  let result = "";
  for (const c of chars) {
    if (!set.has(c)) result += c;
  }
  return result;
}

/**
 * 构建字符池
 */
function buildPool(opts) {
  let pool = "";
  if (opts.includeUpper) pool += filterAmbiguous(UPPER, opts.excludeAmbiguous);
  if (opts.includeLower) pool += filterAmbiguous(LOWER, opts.excludeAmbiguous);
  if (opts.includeDigits) pool += filterAmbiguous(DIGITS, opts.excludeAmbiguous);
  if (opts.includeSymbols) pool += filterAmbiguous(SYMBOLS, opts.excludeAmbiguous);
  return pool || LOWER;
}

/**
 * 使用 crypto.randomBytes 从字符池中随机选取一个字符
 */
function pickRandomChar(pool) {
  const idx = crypto.randomInt(0, pool.length);
  return pool[idx];
}

/**
 * Fisher-Yates 洗牌
 */
function shuffle(str) {
  const arr = [...str];
  for (let i = arr.length - 1; i > 0; i--) {
    const j = crypto.randomInt(0, i + 1);
    [arr[i], arr[j]] = [arr[j], arr[i]];
  }
  return arr.join("");
}

/**
 * 确保密码至少包含每种选定字符类型的一个字符
 */
function ensureCharTypes(pool, opts) {
  const sets = [
    { chars: filterAmbiguous(UPPER, opts.excludeAmbiguous), enabled: opts.includeUpper },
    { chars: filterAmbiguous(LOWER, opts.excludeAmbiguous), enabled: opts.includeLower },
    { chars: filterAmbiguous(DIGITS, opts.excludeAmbiguous), enabled: opts.includeDigits },
    { chars: filterAmbiguous(SYMBOLS, opts.excludeAmbiguous), enabled: opts.includeSymbols },
  ];

  let result = "";
  for (const { chars, enabled } of sets) {
    if (enabled && chars.length > 0) {
      result += pickRandomChar(chars);
    }
  }
  return result;
}

/**
 * 计算信息熵: L * log2(N)
 */
function calcEntropy(length, poolSize) {
  if (poolSize <= 1) return 0;
  return length * Math.log2(poolSize);
}

/**
 * 生成密码
 */
function generate(opts) {
  let length = Math.max(8, Math.min(32, opts.length || 16));

  const pool = buildPool(opts);
  let password = ensureCharTypes(pool, opts);

  while (password.length < length) {
    password += pickRandomChar(pool);
  }

  password = shuffle(password);
  const entropy = calcEntropy(password.length, pool.length);

  return { password, entropy };
}

module.exports = { generate };
