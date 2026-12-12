export default {
  batchImageGuide: {
    title: '图片批量生成',
    description: '一次提交多条提示词，任务完成后可统一下载图片结果'
  },
  // Home Page
  home: {
    viewOnGithub: '在 GitHub 上查看',
    viewDocs: '查看文档',
    docs: '文档',
    switchToLight: '切换到浅色模式',
    switchToDark: '切换到深色模式',
    dashboard: '控制台',
    login: '登录',
    getStarted: '立即开始',
    goToDashboard: '进入控制台',
    // 新增：面向用户的价值主张
    heroSubtitle: '一个密钥，畅用多个 AI 模型',
    heroDescription: '无需管理多个订阅账号，一站式接入 Claude、GPT、Gemini 等主流 AI 服务',
    tags: {
      subscriptionToApi: '订阅转 API',
      stickySession: '会话保持',
      realtimeBilling: '按量计费'
    },
    // 用户痛点区块
    painPoints: {
      title: '你是否也遇到这些问题？',
      items: {
        expensive: {
          title: '订阅费用高',
          desc: '每个 AI 服务都要单独订阅，每月支出越来越多'
        },
        complex: {
          title: '多账号难管理',
          desc: '不同平台的账号、密钥分散各处，管理起来很麻烦'
        },
        unstable: {
          title: '服务不稳定',
          desc: '单一账号容易触发限制，影响正常使用'
        },
        noControl: {
          title: '用量无法控制',
          desc: '不知道钱花在哪了，也无法限制团队成员的使用'
        }
      }
    },
    // 解决方案区块
    solutions: {
      title: '我们帮你解决',
      subtitle: '简单三步，开始省心使用 AI'
    },
    features: {
      unifiedGateway: '一键接入',
      unifiedGatewayDesc: '获取一个 API 密钥，即可调用所有已接入的 AI 模型，无需分别申请。',
      multiAccount: '稳定可靠',
      multiAccountDesc: '智能调度多个上游账号，自动切换和负载均衡，告别频繁报错。',
      balanceQuota: '用多少付多少',
      balanceQuotaDesc: '按实际使用量计费，支持设置配额上限，团队用量一目了然。'
    },
    // 优势对比
    comparison: {
      title: '为什么选择我们？',
      headers: {
        feature: '对比项',
        official: '官方订阅',
        us: '本平台'
      },
      items: {
        pricing: {
          feature: '付费方式',
          official: '固定月费，用不完也付',
          us: '按量付费，用多少付多少'
        },
        models: {
          feature: '模型选择',
          official: '单一服务商',
          us: '多模型随意切换'
        },
        management: {
          feature: '账号管理',
          official: '每个服务单独管理',
          us: '统一密钥，一站管理'
        },
        stability: {
          feature: '服务稳定性',
          official: '单账号易触发限制',
          us: '多账号池，自动切换'
        },
        control: {
          feature: '用量控制',
          official: '无法限制',
          us: '可设配额、查明细'
        }
      }
    },
    providers: {
      title: '已支持的 AI 模型',
      description: '一个 API，多种选择',
      supported: '已支持',
      soon: '即将推出',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: '更多'
    },
    // CTA 区块
    cta: {
      title: '准备好开始了吗？',
      description: '注册即可获得免费试用额度，体验一站式 AI 服务',
      button: '免费注册'
    },
    footer: {
      allRightsReserved: '保留所有权利。'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key 用量查询',
    subtitle: '输入您的 API Key 以查看实时消费金额与使用状态',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: '查询',
    querying: '查询中...',
    privacyNote: '您的 Key 仅在浏览器本地处理，不会被存储',
    dateRange: '统计范围:',
    dateRangeToday: '今日',
    dateRange7d: '7 天',
    dateRange30d: '30 天',
    dateRange90d: '90 天',
    dateRangeCustom: '自定义',
    apply: '应用',
    used: '已使用',
    detailInfo: '详细信息',
    tokenStats: 'Token 统计',
    dailyDetail: '按日明细',
    modelStats: '模型用量统计',
    // Table headers
    date: '日期',
    model: '模型',
    requests: '请求数',
    inputTokens: '输入 Tokens',
    outputTokens: '输出 Tokens',
    cacheCreationTokens: '缓存创建',
    cacheReadTokens: '缓存读取',
    cacheWriteTokens: '缓存写入',
    totalTokens: '总 Tokens',
    cost: '费用',
    // Status
    quotaMode: 'Key 限额模式',
    walletBalance: '钱包余额',
    // Ring card titles
    totalQuota: '总额度',
    limit5h: '5 小时限额',
    limitDaily: '日限额',
    limit7d: '7 天限额',
    limitWeekly: '周限额',
    limitMonthly: '月限额',
    // Detail rows
    remainingQuota: '剩余额度',
    expiresAt: '过期时间',
    todayExpires: '(今日到期)',
    daysLeft: '({days} 天)',
    usedQuota: '已用额度',
    resetNow: '即将重置',
    subscriptionType: '订阅类型',
    billingType: '计费方式',
    subscriptionExpires: '订阅到期',
    // Usage stat cells
    todayRequests: '今日请求',
    todayInputTokens: '今日输入',
    todayOutputTokens: '今日输出',
    todayTokens: '今日 Tokens',
    todayCacheCreation: '今日缓存创建',
    todayCacheRead: '今日缓存读取',
    todayCost: '今日费用',
    rpmTpm: 'RPM / TPM',
    totalRequests: '累计请求',
    totalInputTokens: '累计输入',
    totalOutputTokens: '累计输出',
    totalTokensLabel: '累计 Tokens',
    totalCacheCreation: '累计缓存创建',
    totalCacheRead: '累计缓存读取',
    totalCost: '累计费用',
    avgDuration: '平均耗时',
    // Messages
    enterApiKey: '请输入 API Key',
    querySuccess: '查询成功',
    queryFailed: '查询失败',
    queryFailedRetry: '查询失败，请稍后重试',
    noDailyUsage: '暂无按日用量数据',
    // API docs
    api: {
      title: 'API 接口',
      description: '用同一个 API Key 调用下面的接口，即可在脚本、监控面板或其他系统中获取本页的用量数据。返回 JSON，金额单位为美元。',
      endpoint: '请求地址',
      auth: '认证方式',
      authNote: '把 API Key 放在 Authorization 请求头（Bearer 方式）中，也可以改用 x-api-key 请求头。',
      params: '查询参数（均可选）',
      paramStartDate: '模型统计（model_stats）的开始日期，格式 YYYY-MM-DD，默认 30 天前',
      paramEndDate: '模型统计的结束日期（包含当天），格式 YYYY-MM-DD，默认今天',
      paramDays: '按日明细（daily_usage）返回最近多少天，1–90，默认 30',
      paramTimezone: '按日明细使用的时区，IANA 名称，例如 Asia/Shanghai',
      example: '请求示例',
      response: '主要返回字段',
      fieldStatus: 'Key 当前状态与是否可用',
      fieldUsage: '今日 / 累计用量：requests、input_tokens、output_tokens、cache_creation_tokens、cache_read_tokens、total_tokens、cost（标准费用）',
      fieldRate: '当前每分钟请求数 / Token 数',
      fieldDaily: '按日明细：date、requests、各类 tokens、cost（标准费用）',
      fieldModels: '所选日期范围内按模型汇总的用量与 cost（标准费用）',
      recordsTitle: '请求记录接口',
      recordsDescription: '分页返回当前 Key 的每一条请求记录（按时间倒序），并附带与上游请求溯源的比对结果：命中时给出实际承载请求的账号，否则标记为未命中。',
      paramPage: '页码，从 1 开始，默认 1',
      paramPageSize: '每页条数，1–100，默认 20',
      paramRecordsRange: '可选的日期范围，格式 YYYY-MM-DD（包含首尾两天）；不传则返回全部记录',
      paramRecordsTimezone: '解析日期范围所用的时区，IANA 名称，例如 Asia/Shanghai',
      fieldRecordItems: '请求记录：created_at、model、input_tokens、output_tokens、cache_creation_tokens、cache_read_tokens、cost（标准费用）、duration_ms',
      fieldRecordProvenance: '溯源结果：status 为 matched（命中，附 account_label、masked_email）、unmatched（未命中）、pending（上游数据尚未同步到该时间）或 disabled（未启用）',
      fieldRecordPaging: '记录总数与总页数',
      fieldRecordAsOf: '上游溯源数据已同步到的时间点',
      copy: '复制',
    },
    records: {
      title: '请求记录',
      total: '共 {count} 条',
      syncedTo: '溯源数据同步至 {time}',
      pageSize: '每页条数',
      perPage: '{n} 条/页',
      refresh: '刷新',
      empty: '所选范围内没有请求记录',
      loadFailed: '请求记录加载失败，请稍后重试',
      time: '时间',
      model: '模型',
      input: '输入',
      output: '输出',
      cacheWrite: '缓存写',
      cacheRead: '缓存读',
      cost: '费用',
      duration: '耗时',
      account: '账号',
      unmatched: '未命中',
      pending: '待同步',
      unknownAccount: '账号未知',
      page: '第 {page} / {pages} 页',
      prev: '上一页',
      next: '下一页',
    },
    hub: {
      title: '账号池 · 请求溯源',
      subtitle: '查看 Anthropic 上游账号池的状态与用量窗口，并按 API Key 追溯每次请求由哪个上游账号承载',
      noticeTitle: '并非所有分组和请求都可以溯源',
      noticeBody: '只有接入了溯源数据源的分组，请求才能对应到具体的上游账号；其他分组的请求，以及发生在同步窗口之外、或上游尚未回传记录的请求，都会显示为「未命中」。账号池列表也只包含可溯源渠道的账号。',
    },
    tabs: {
      usage: 'API Key 用量查询',
      pool: '账号池',
      provenance: '请求溯源',
    },
    trace: {
      pageTitle: '请求溯源',
      pageSubtitle: '输入 API Key 查看自己的全部请求记录，并比对出每个请求实际由上游哪个账号承载',
      emptyHint: '输入 API Key 后点击查询，查看请求记录与承载账号',
      rangeAll: '全部',
    },
    provenance: {
      pageTitle: '账号池',
      pageSubtitle: '查看上游账号池的状态、调度与用量窗口，数据定时同步',
      title: '账号列表',
      total: '共 {count} 个',
      defaultSort: '正常优先 · 同状态 ID 倒序',
      name: '名称',
      accountId: '账号 ID',
      platformType: '平台/类型',
      status: '状态',
      schedule: '调度',
      usageWindows: '用量窗口',
      createdAt: '创建时间',
      all: '全部',
      search: '搜索名称、邮箱或 ID',
      refresh: '刷新',
      sampledAt: '数据采样于 {time}',
      stale: '上游暂时不可用，当前显示的是上一次获取到的数据。',
      loadFailed: '请求溯源数据加载失败，请稍后重试',
      notConfigured: '请求溯源尚未配置',
      empty: '没有匹配的账号',
      prev: '上一页',
      next: '下一页',
      page: '第 {page} / {pages} 页',
      scheduleOn: '调度开启',
      scheduleOff: '调度关闭',
      states: {
        normal: '正常',
        limited: '限额',
        restricted: '受限',
      },
    },
  },

  // Key Standard Usage Query Page (standard cost only, no login)
  keyStandardUsage: {
    title: 'API Key 标准用量查询',
    subtitle: '输入您的 API Key，查看按模型标准价格计算的用量与费用',
    badge: '标准计费',
    standardCost: '标准费用',
    todayStandardCost: '今日标准费用',
    rangeStandardCost: '所选范围标准费用',
    totalStandardCost: '累计标准费用',
    requestsCount: '{count} 次请求',
    note: '标准费用按模型官方价格计算，未计入分组倍率，仅供用量参考，不代表实际扣费金额。',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API 安装向导',
    description: '配置您的 Sub2API 实例',
    database: {
      title: '数据库配置',
      description: '连接到您的 PostgreSQL 数据库',
      host: '主机',
      port: '端口',
      username: '用户名',
      password: '密码',
      databaseName: '数据库名称',
      sslMode: 'SSL 模式',
      passwordPlaceholder: '密码',
      ssl: {
        disable: '禁用',
        require: '要求',
        verifyCa: '验证 CA',
        verifyFull: '完全验证'
      }
    },
    redis: {
      title: 'Redis 配置',
      description: '连接到您的 Redis 服务器',
      host: '主机',
      port: '端口',
      username: '用户名（可选）',
      password: '密码（可选）',
      database: '数据库',
      usernamePlaceholder: '默认用户留空',
      passwordPlaceholder: '密码',
      enableTls: '启用 TLS',
      enableTlsHint: '连接 Redis 时使用 TLS（公共 CA 证书）'
    },
    admin: {
      title: '管理员账户',
      description: '创建您的管理员账户',
      email: '邮箱',
      password: '密码',
      confirmPassword: '确认密码',
      passwordPlaceholder: '至少 8 个字符',
      confirmPasswordPlaceholder: '确认密码',
      passwordMismatch: '密码不匹配'
    },
    ready: {
      title: '准备安装',
      description: '检查您的配置并完成安装',
      database: '数据库',
      redis: 'Redis',
      adminEmail: '管理员邮箱'
    },
    status: {
      testing: '测试中...',
      success: '连接成功',
      testConnection: '测试连接',
      installing: '安装中...',
      completeInstallation: '完成安装',
      completed: '安装完成！',
      redirecting: '正在跳转到登录页面...',
      restarting: '服务正在重启，请稍候...',
      timeout: '服务重启时间超出预期，请手动刷新页面。'
    }
  },

  // Common
}
