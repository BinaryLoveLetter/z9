import { describe, it, expect, vi } from 'vitest'

// Mock vscode 模块，inlineCompletion.ts 在运行时依赖 vscode，
// 但被测函数 alignIndent/inferIndent 不调用任何 vscode API。
vi.mock('vscode', () => ({}))

import { alignIndent, inferIndent, shouldSkipCompletion, deduplicatePrefix, cacheKey, isCacheValid, findContextStartLine, findContextEndLine } from './inlineCompletion'

describe('alignIndent', () => {
  it('currentIndent 为空时直接返回原文本', () => {
    expect(alignIndent('console.log(x);', '')).toBe('console.log(x);')
  })

  it('currentIndent 为空时多行文本也原样返回', () => {
    const text = 'if (x) {\n  console.log(x);\n}'
    expect(alignIndent(text, '')).toBe(text)
  })

  it('单行补全以 currentIndent 开头时去掉前缀', () => {
    expect(alignIndent('    console.log(x);', '    ')).toBe('console.log(x);')
  })

  it('单行补全不以 currentIndent 开头时保持原样', () => {
    expect(alignIndent('console.log(x);', '    ')).toBe('console.log(x);')
  })

  it('多行补全：每行都以 currentIndent 开头时全部去掉', () => {
    const text = '    if (x) {\n        console.log(x);\n    }'
    const expected = 'if (x) {\n    console.log(x);\n}'
    expect(alignIndent(text, '    ')).toBe(expected)
  })

  it('多行补全：部分行以 currentIndent 开头时只处理匹配行', () => {
    const text = '    line1\nline2\n    line3'
    const expected = 'line1\nline2\nline3'
    expect(alignIndent(text, '    ')).toBe(expected)
  })

  it('多行补全：空行保持原样', () => {
    const text = '    line1\n\n    line3'
    const expected = 'line1\n\nline3'
    expect(alignIndent(text, '    ')).toBe(expected)
  })

  it('currentIndent 为 tab 时正常工作', () => {
    const text = '\tif (x) {\n\t\tconsole.log(x);\n\t}'
    const expected = 'if (x) {\n\tconsole.log(x);\n}'
    expect(alignIndent(text, '\t')).toBe(expected)
  })

  it('currentIndent 为混合缩进（空格+tab）时正常工作', () => {
    const indent = '  \t'
    const text = '  \tline1\n  \t\tline2'
    const expected = 'line1\n\tline2'
    expect(alignIndent(text, indent)).toBe(expected)
  })

  it('补全行缩进比 currentIndent 更深时只去掉前缀部分，保留额外缩进', () => {
    const text = '    \tconsole.log(x);'
    const expected = '\tconsole.log(x);'
    expect(alignIndent(text, '    ')).toBe(expected)
  })

  it('补全行缩进比 currentIndent 更浅时保持原样', () => {
    const text = '  line1'
    expect(alignIndent(text, '    ')).toBe('  line1')
  })

  it('补全行缩进与 currentIndent 完全相同时变成空行', () => {
    expect(alignIndent('    ', '    ')).toBe('')
  })

  it('多行补全：第一行无缩进、后续行有 currentIndent 前缀', () => {
    const text = 'if (x) {\n    console.log(x);\n}'
    const expected = 'if (x) {\nconsole.log(x);\n}'
    expect(alignIndent(text, '    ')).toBe(expected)
  })

  it('真实场景：光标在 4 空格缩进后，LLM 返回自带 4 空格的代码块', () => {
    const indent = '    '
    const completion = '    if (x) {\n        console.log(x);\n    }'
    const aligned = alignIndent(completion, indent)
    // 插入后由光标位置自然补上 4 空格，结果正确
    expect(aligned).toBe('if (x) {\n    console.log(x);\n}')
  })
})

describe('inferIndent', () => {
  it('空文本直接返回', () => {
    expect(inferIndent('', '    ')).toBe('')
  })

  it('单行补全去掉前导空白，由光标位置补上', () => {
    expect(inferIndent('    console.log(x);', '    ')).toBe('console.log(x);')
  })

  it('单行补全无缩进时保持原样', () => {
    expect(inferIndent('console.log(x);', '    ')).toBe('console.log(x);')
  })

  it('单行补全 currentIndent 为空时去掉前导空白', () => {
    expect(inferIndent('  console.log(x);', '')).toBe('console.log(x);')
  })

  it('多行补全：LLM 缩进与 currentIndent 相同，保持相对缩进', () => {
    const text = '    if (x) {\n        doSomething();\n    }'
    // minIndent = '    '，去掉后每行加 currentIndent（第一行除外）
    // 第一行：'if (x) {'（光标位置补上 4 空格）
    // 第二行：'    doSomething();' + '    ' = '        doSomething();'
    // 第三行：'}' + '    ' = '    }'
    const expected = 'if (x) {\n        doSomething();\n    }'
    expect(inferIndent(text, '    ')).toBe(expected)
  })

  it('多行补全：LLM 缩进与 currentIndent 不同，重新对齐', () => {
    // 光标 6 空格，LLM 返回 4 空格基准的代码块
    const text = '    if (x) {\n        doSomething();\n    }'
    // minIndent = '    '（4 空格）
    // 第一行：'if (x) {'（光标位置补上 6 空格）
    // 第二行：'    doSomething();' + '      ' = '          doSomething();'
    // 第三行：'}' + '      ' = '      }'
    const expected = 'if (x) {\n          doSomething();\n      }'
    expect(inferIndent(text, '      ')).toBe(expected)
  })

  it('多行补全：LLM 第一行无缩进，后续行有缩进', () => {
    const text = 'if (x) {\n    doSomething();\n}'
    // minIndent = ''（第一行无缩进）
    // 第一行：'if (x) {'（光标位置补上 4 空格）
    // 第二行：'    doSomething();' + '    ' = '        doSomething();'
    // 第三行：'}' + '    ' = '    }'
    const expected = 'if (x) {\n        doSomething();\n    }'
    expect(inferIndent(text, '    ')).toBe(expected)
  })

  it('多行补全：currentIndent 为空时保持相对缩进', () => {
    const text = 'if (x) {\n  doSomething();\n}'
    // minIndent = ''，每行去掉 '' 加上 ''（第一行除外）
    const expected = 'if (x) {\n  doSomething();\n}'
    expect(inferIndent(text, '')).toBe(expected)
  })

  it('多行补全：空行保持空', () => {
    const text = '    line1\n\n    line3'
    // minIndent = '    '
    // 第一行：'line1'
    // 第二行：''（空行保持空）
    // 第三行：'line3' + '    ' = '    line3'
    const expected = 'line1\n\n    line3'
    expect(inferIndent(text, '    ')).toBe(expected)
  })

  it('多行补全：tab 缩进正常工作', () => {
    const text = '\tif (x) {\n\t\tdoSomething();\n\t}'
    // minIndent = '\t'
    // 第一行：'if (x) {'（光标位置补上 1 tab）
    // 第二行：'\tdoSomething();' + '\t' = '\t\tdoSomething();'
    // 第三行：'}' + '\t' = '\t}'
    const expected = 'if (x) {\n\t\tdoSomething();\n\t}'
    expect(inferIndent(text, '\t')).toBe(expected)
  })

  it('多行补全：混合缩进（空格+tab）正常工作', () => {
    const indent = '  \t'
    const text = '  \tline1\n  \t\tline2'
    // minIndent = '  \t'
    // 第一行：'line1'
    // 第二行：'\tline2' + '  \t' = '  \t\tline2'
    const expected = 'line1\n  \t\tline2'
    expect(inferIndent(text, indent)).toBe(expected)
  })

  it('多行补全：全空行文本直接返回', () => {
    const text = '\n\n\n'
    expect(inferIndent(text, '    ')).toBe(text)
  })

  it('真实场景 1：光标 4 空格，LLM 返回自带 4 空格的代码块', () => {
    const text = '    if (x) {\n        console.log(x);\n    }'
    const expected = 'if (x) {\n        console.log(x);\n    }'
    expect(inferIndent(text, '    ')).toBe(expected)
  })

  it('真实场景 2：光标 6 空格，LLM 返回 4 空格基准的代码块', () => {
    const text = '    if (x) {\n        doSomething();\n    }'
    const expected = 'if (x) {\n          doSomething();\n      }'
    expect(inferIndent(text, '      ')).toBe(expected)
  })

  it('真实场景 3：光标 2 空格，LLM 返回无缩进的代码块', () => {
    const text = 'if (x) {\n  doSomething();\n}'
    const expected = 'if (x) {\n    doSomething();\n  }'
    expect(inferIndent(text, '  ')).toBe(expected)
  })
})

describe('shouldSkipCompletion', () => {
  it('空行跳过补全', () => {
    expect(shouldSkipCompletion('')).toBe(true)
    expect(shouldSkipCompletion('   ')).toBe(true)
    expect(shouldSkipCompletion('\t\t')).toBe(true)
  })

  it('分号后跳过补全（语句结束）', () => {
    expect(shouldSkipCompletion('const x = 1;')).toBe(true)
    expect(shouldSkipCompletion('console.log(x);')).toBe(true)
    expect(shouldSkipCompletion('  return 42;')).toBe(true)
  })

  it('右大括号后跳过补全（块结束）', () => {
    expect(shouldSkipCompletion('}')).toBe(true)
    expect(shouldSkipCompletion('  }')).toBe(true)
    expect(shouldSkipCompletion('if (x) { return; }')).toBe(true)
  })

  it('注释行跳过补全（// 开头）', () => {
    expect(shouldSkipCompletion('// 这是注释')).toBe(true)
    expect(shouldSkipCompletion('  // 缩进注释')).toBe(true)
    expect(shouldSkipCompletion('// TODO: fix this')).toBe(true)
  })

  it('注释行跳过补全（# 开头，Python）', () => {
    expect(shouldSkipCompletion('# Python 注释')).toBe(true)
    expect(shouldSkipCompletion('  # 缩进注释')).toBe(true)
  })

  it('正常代码不跳过补全', () => {
    expect(shouldSkipCompletion('const x =')).toBe(false)
    expect(shouldSkipCompletion('function foo(')).toBe(false)
    expect(shouldSkipCompletion('console.')).toBe(false)
    expect(shouldSkipCompletion('arr[0]')).toBe(false)
    expect(shouldSkipCompletion('func()')).toBe(false)
    expect(shouldSkipCompletion('obj.prop')).toBe(false)
  })

  it('右括号后不跳过（可能链式调用）', () => {
    expect(shouldSkipCompletion('func()')).toBe(false)
    expect(shouldSkipCompletion('arr.filter(x => x > 0)')).toBe(false)
  })

  it('右方括号后不跳过（可能索引访问）', () => {
    expect(shouldSkipCompletion('arr[0]')).toBe(false)
    expect(shouldSkipCompletion('obj["key"]')).toBe(false)
  })

  it('点号后不跳过（链式访问）', () => {
    expect(shouldSkipCompletion('console.')).toBe(false)
    expect(shouldSkipCompletion('obj.prop.')).toBe(false)
  })

  it('行尾注释不跳过（整行不以 // 或 # 开头）', () => {
    expect(shouldSkipCompletion('const x = 1; /* 行尾注释')).toBe(false)
    expect(shouldSkipCompletion('const x = 1; // 行尾注释')).toBe(false)
  })
})

describe('deduplicatePrefix', () => {
  it('空补全直接返回', () => {
    expect(deduplicatePrefix('', 'const x =')).toBe('')
  })

  it('空 prefix 直接返回原补全', () => {
    expect(deduplicatePrefix('1;', '')).toBe('1;')
  })

  it('prefix 末尾是字母时不去重（避免误匹配变量名）', () => {
    // prefix = "x"，completion = "xyz" 不应去重
    expect(deduplicatePrefix('xyz', 'x')).toBe('xyz')
    expect(deduplicatePrefix('count', 'count')).toBe('count')
  })

  it('prefix 末尾是数字时不去重', () => {
    expect(deduplicatePrefix('123', '1')).toBe('123')
  })

  it('prefix 末尾是下划线时不去重', () => {
    expect(deduplicatePrefix('foo_bar', 'foo_')).toBe('foo_bar')
  })

  it('prefix 末尾是空格时去重：const x = ', () => {
    expect(deduplicatePrefix('const x = 1;', 'const x = ')).toBe('1;')
  })

  it('prefix 末尾是等号时去重：const x =', () => {
    // 注意：等号是非字母数字下划线，可以触发去重
    expect(deduplicatePrefix('const x = 1;', 'const x =')).toBe(' 1;')
  })

  it('prefix 末尾是左括号时去重：function foo(', () => {
    expect(deduplicatePrefix('function foo() {', 'function foo(')).toBe(') {')
  })

  it('prefix 末尾是点号时去重：console.', () => {
    expect(deduplicatePrefix('console.log(x);', 'console.')).toBe('log(x);')
  })

  it('保留 completion 第一行的前导缩进', () => {
    // prefix = "  console."（2 空格缩进），completion = "  console.log(x);"
    // 去重后应保留 2 空格缩进："  log(x);"
    expect(deduplicatePrefix('  console.log(x);', '  console.')).toBe('  log(x);')
  })

  it('completion 第一行完全等于 prefixContent 时去掉整行', () => {
    // prefix = "const x = 1;"，completion = "const x = 1;\nconst y = 2;"
    // 第一行完全重复，去掉整行
    expect(deduplicatePrefix('const x = 1;\nconst y = 2;', 'const x = 1;')).toBe('const y = 2;')
  })

  it('completion 第一行不以 prefixContent 开头时不处理', () => {
    expect(deduplicatePrefix('log(x);', 'console.')).toBe('log(x);')
    expect(deduplicatePrefix('return 42;', 'const x =')).toBe('return 42;')
  })

  it('多行补全去重：只处理第一行', () => {
    const completion = 'function foo() {\n  return 1;\n}'
    const prefix = 'function foo('
    expect(deduplicatePrefix(completion, prefix)).toBe(') {\n  return 1;\n}')
  })

  it('prefix 只有空白时不处理', () => {
    expect(deduplicatePrefix('1;', '   ')).toBe('1;')
    expect(deduplicatePrefix('1;', '\t\t')).toBe('1;')
  })

  it('prefix 跨行时取最后一行', () => {
    // prefix 包含换行，取最后一行 "console." 作为匹配依据
    const prefix = 'const x = 1;\nconsole.'
    const completion = 'console.log(x);'
    expect(deduplicatePrefix(completion, prefix)).toBe('log(x);')
  })

  it('真实场景：LLM 重复了整个 prefix 行', () => {
    const prefix = '  const result = '
    const completion = '  const result = await fetch(url);'
    expect(deduplicatePrefix(completion, prefix)).toBe('  await fetch(url);')
  })

  it('真实场景：LLM 重复了函数签名', () => {
    const prefix = 'function calculate('
    const completion = 'function calculate(a, b) {\n  return a + b;\n}'
    // 去重后去掉 'function calculate('（包括左括号），剩下 'a, b) {'
    expect(deduplicatePrefix(completion, prefix)).toBe('a, b) {\n  return a + b;\n}')
  })
})

describe('cacheKey', () => {
  it('相同 prefix 和 suffix 生成相同 key', () => {
    const k1 = cacheKey('const x =', '\nconst y = 2;')
    const k2 = cacheKey('const x =', '\nconst y = 2;')
    expect(k1).toBe(k2)
  })

  it('不同 prefix 生成不同 key', () => {
    const k1 = cacheKey('const x =', '\n}')
    const k2 = cacheKey('const y =', '\n}')
    expect(k1).not.toBe(k2)
  })

  it('不同 suffix 生成不同 key', () => {
    const k1 = cacheKey('const x =', '\n}')
    const k2 = cacheKey('const x =', '\nreturn x;')
    expect(k1).not.toBe(k2)
  })

  it('prefix 和 suffix 拼接不会混淆（分隔符作用）', () => {
    // 'ab' + 'cd' 不应等于 'a' + 'bcd'
    const k1 = cacheKey('ab', 'cd')
    const k2 = cacheKey('a', 'bcd')
    expect(k1).not.toBe(k2)
  })

  it('超过 200 字符的 prefix 被截断', () => {
    const longPrefix = 'x'.repeat(300)
    const shortPrefix = 'x'.repeat(200)
    // 截断后应与 200 字符的 prefix 生成相同 key
    expect(cacheKey(longPrefix, 'suffix')).toBe(cacheKey(shortPrefix, 'suffix'))
  })

  it('超过 200 字符的 suffix 被截断', () => {
    const longSuffix = 'y'.repeat(300)
    const shortSuffix = 'y'.repeat(200)
    expect(cacheKey('prefix', longSuffix)).toBe(cacheKey('prefix', shortSuffix))
  })

  it('空字符串正常处理', () => {
    expect(cacheKey('', '')).toBe('\u0000')
    expect(cacheKey('prefix', '')).toBe('prefix\u0000')
    expect(cacheKey('', 'suffix')).toBe('\u0000suffix')
  })
})

describe('isCacheValid', () => {
  it('未过期的缓存有效', () => {
    const entry = { result: '1;', ts: 1000 }
    const now = 1000 + 60000 // 1 分钟后
    const ttl = 5 * 60 * 1000 // 5 分钟
    expect(isCacheValid(entry, now, ttl)).toBe(true)
  })

  it('已过期的缓存无效', () => {
    const entry = { result: '1;', ts: 1000 }
    const now = 1000 + 6 * 60 * 1000 // 6 分钟后（超过 5 分钟 TTL）
    const ttl = 5 * 60 * 1000
    expect(isCacheValid(entry, now, ttl)).toBe(false)
  })

  it('刚好过期的缓存无效（边界：now - ts === ttl）', () => {
    const entry = { result: '1;', ts: 1000 }
    const now = 1000 + 5 * 60 * 1000 // 刚好 5 分钟
    const ttl = 5 * 60 * 1000
    expect(isCacheValid(entry, now, ttl)).toBe(false)
  })

  it('刚写入的缓存有效', () => {
    const now = Date.now()
    const entry = { result: '1;', ts: now }
    expect(isCacheValid(entry, now, 5 * 60 * 1000)).toBe(true)
  })

  it('时间戳为 0 的缓存在大 TTL 下有效', () => {
    const entry = { result: '1;', ts: 0 }
    expect(isCacheValid(entry, 1000, 2000)).toBe(true)
  })

  it('时间戳为 0 的缓存在小 TTL 下无效', () => {
    const entry = { result: '1;', ts: 0 }
    expect(isCacheValid(entry, 5000, 1000)).toBe(false)
  })
})

describe('findContextStartLine', () => {
  it('没有空行时返回 maxLines 限制的起始行', () => {
    const lines = ['line0', 'line1', 'line2', 'line3', 'line4']
    // cursorLine=4, maxLines=3 → start=max(0,1)=1，无空行，返回 1
    expect(findContextStartLine(lines, 4, 3)).toBe(1)
  })

  it('有空行时返回空行下一行', () => {
    const lines = ['line0', '', 'line2', 'line3', 'line4']
    // cursorLine=4, maxLines=5 → start=max(0,-1)=0
    // 从 line3 向前扫描，line2 非空，line1 是空行 → 返回 2（空行下一行）
    expect(findContextStartLine(lines, 4, 5)).toBe(2)
  })

  it('光标在文件开头时返回 0', () => {
    const lines = ['line0', 'line1', 'line2']
    expect(findContextStartLine(lines, 0, 10)).toBe(0)
  })

  it('maxLines 大于光标行号时返回 0', () => {
    const lines = ['line0', 'line1', 'line2', 'line3']
    // cursorLine=2, maxLines=10 → start=max(0,-8)=0，无空行，返回 0
    expect(findContextStartLine(lines, 2, 10)).toBe(0)
  })

  it('多个空行时返回最近的空行下一行', () => {
    const lines = ['line0', '', 'line2', '', 'line4', 'line5']
    // cursorLine=5, maxLines=10 → start=0
    // 从 line4 向前扫描，line3 是空行 → 返回 4（最近的空行下一行）
    expect(findContextStartLine(lines, 5, 10)).toBe(4)
  })

  it('空行在 maxLines 边界外时不影响结果', () => {
    const lines = ['line0', '', 'line2', 'line3', 'line4', 'line5']
    // cursorLine=5, maxLines=2 → start=max(0,3)=3
    // 从 line4 向前扫描到 line3，都在范围内，无空行，返回 3
    // line1 的空行在边界外，不影响
    expect(findContextStartLine(lines, 5, 2)).toBe(3)
  })

  it('只含空白字符的行也视为空行', () => {
    const lines = ['line0', '  \t  ', 'line2', 'line3']
    // cursorLine=3, maxLines=10 → start=0
    // line2 非空，line1 是空白行（trim 后为空）→ 返回 2
    expect(findContextStartLine(lines, 3, 10)).toBe(2)
  })

  it('光标行紧邻空行时返回光标行', () => {
    const lines = ['line0', '', 'line2']
    // cursorLine=2, maxLines=10 → start=0
    // 从 line1 向前扫描，line1 是空行 → 返回 2（空行下一行就是光标行）
    expect(findContextStartLine(lines, 2, 10)).toBe(2)
  })
})

describe('findContextEndLine', () => {
  it('没有空行时返回 maxLines 限制的结束行', () => {
    const lines = ['line0', 'line1', 'line2', 'line3', 'line4']
    // cursorLine=0, maxLines=3 → end=min(5,4)=4，无空行，返回 4
    expect(findContextEndLine(lines, 0, 3)).toBe(4)
  })

  it('有空行时返回空行前一行', () => {
    const lines = ['line0', 'line1', '', 'line3', 'line4']
    // cursorLine=0, maxLines=3 → end=min(5,4)=4
    // 从 line1 向后扫描，line1 非空，line2 是空行 → 返回 2（空行前）
    expect(findContextEndLine(lines, 0, 3)).toBe(2)
  })

  it('光标在文件末尾时返回文件长度', () => {
    const lines = ['line0', 'line1', 'line2']
    // cursorLine=2, maxLines=10 → end=min(3,13)=3，无空行，返回 3
    expect(findContextEndLine(lines, 2, 10)).toBe(3)
  })

  it('maxLines 大于剩余行数时返回文件长度', () => {
    const lines = ['line0', 'line1', 'line2', 'line3']
    // cursorLine=1, maxLines=10 → end=min(4,12)=4，无空行，返回 4
    expect(findContextEndLine(lines, 1, 10)).toBe(4)
  })

  it('多个空行时返回最近的空行前一行', () => {
    const lines = ['line0', 'line1', '', 'line3', '', 'line5']
    // cursorLine=0, maxLines=10 → end=6
    // 从 line1 向后扫描，line1 非空，line2 是空行 → 返回 2（最近的空行前）
    expect(findContextEndLine(lines, 0, 10)).toBe(2)
  })

  it('空行在 maxLines 边界外时不影响结果', () => {
    const lines = ['line0', 'line1', 'line2', '', 'line4', 'line5']
    // cursorLine=0, maxLines=2 → end=min(6,3)=3
    // 从 line1 向后扫描到 line2，都在范围内，无空行，返回 3
    // line3 的空行在边界外，不影响
    expect(findContextEndLine(lines, 0, 2)).toBe(3)
  })

  it('只含空白字符的行也视为空行', () => {
    const lines = ['line0', 'line1', '  \t  ', 'line3']
    // cursorLine=0, maxLines=10 → end=4
    // line1 非空，line2 是空白行 → 返回 2
    expect(findContextEndLine(lines, 0, 10)).toBe(2)
  })

  it('光标行紧邻空行时返回光标行下一行', () => {
    const lines = ['line0', '', 'line2']
    // cursorLine=0, maxLines=10 → end=3
    // 从 line1 向后扫描，line1 是空行 → 返回 1（空行前）
    expect(findContextEndLine(lines, 0, 10)).toBe(1)
  })
})
