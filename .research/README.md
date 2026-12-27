# 两个端点都显示数字 1，该选哪种复数形式？

法语数量区间使用紧凑记法，最多保留零位小数。1、一百万、十亿的数字部分都可以是 1。若拿这个数字去选整句文案，区间的含义就丢了。将两个原始数值按显示顺序交给 [`PluralRules.SelectRange`](../pluralrules/range.go)，让它按对应的语言和舍入选项选类别。

## 哪些端点算相同

[公开示例](../pluralrules/example_test.go)固定终点为一百万，只改变起点就能得到 `other` 和 `many` 两种结果。[法语用例](../pluralrules/range_test.go)同时覆盖长式和短式。以下结果使用 `CompactNotation` 和 `MaximumFractionDigits: new(0)`。

| 起点 → 终点 | 两端的单值类别 | 区间类别 | 决定因素 |
| --- | --- | --- | --- |
| 1 → 1,000,000 | one、many | other | 尾数相同，量级不同 |
| 1,000,000 → 1,000,000,000 | many、many | other | 类别相同，量级仍不同 |
| 999,500 → 1,000,000 | many、many | many | 舍入进位后，两端都表示一百万 |

[`resolveDecimalAppend`](../pluralrules/pluralrules.go) 保留舍入后的无符号数字和指数。紧凑记法下，`SelectRange` 在两者都相同时使用起点的类别，否则按原顺序查[区间表](../internal/cldr/plural/range.go)。

## 从其他实现迁移时检查两件事

1. 两端如何比较？[ECMA-402 的 `ResolvePluralRange`](../.references/ecma402/spec/pluralrules.html) 先比较格式化结果。[FormatJS](../.references/formatjs/packages/ecma402-abstract/PluralRules/ResolvePluralRange.ts) 分别求两个端点的结果，[V8](../.references/node/deps/v8/src/objects/js-plural-rules-internal.cc) 把格式化后的完整区间交给 ICU。应用无需从带单位的页面文本反推数值。
2. 查不到类别组合时用什么？[FormatJS 的 `PluralRuleSelectRange`](../.references/formatjs/packages/intl-pluralrules/index.ts) 回退到终点类别。[本库约定](../SPECS/40-pluralrules.md)回退到 `other`。捷克语用例中，1 到 2 得到 `few`，2 到 1 得到 `other`。调用前排序会改变答案。

即使只显示单值，也要分开考虑数字里的量词与整句的选词。[俄语示例](../compact_contract_test.go)把 2000 显示成“2 тысячи”，对应的消息类别仍是 `many`。

## 拿到 `other` 就能显示文案吗？

先检查错误。上表前两行都可以用 `other` 选词。若端点为 NaN，`SelectRange` 同样返回 `other`，同时给出 [`intl.ErrInvalidValue`](../errors.go)。[错误处理示例](../pluralrules/example_test.go)在终点无效时只显示 `end NaN`，让用户修正终点。
