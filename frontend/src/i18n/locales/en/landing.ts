export default {
  batchImageGuide: {
    title: 'Batch Image Generation',
    description: 'Submit multiple prompts in one job and download the generated images when complete'
  },
  // Home Page
  home: {
    viewOnGithub: 'View on GitHub',
    viewDocs: 'View Documentation',
    docs: 'Docs',
    switchToLight: 'Switch to Light Mode',
    switchToDark: 'Switch to Dark Mode',
    dashboard: 'Dashboard',
    login: 'Login',
    getStarted: 'Get Started',
    goToDashboard: 'Go to Dashboard',
    // User-focused value proposition
    heroSubtitle: 'One Key, All AI Models',
    heroDescription: 'No need to manage multiple subscriptions. Access Claude, GPT, Gemini and more with a single API key',
    tags: {
      subscriptionToApi: 'Subscription to API',
      stickySession: 'Session Persistence',
      realtimeBilling: 'Pay As You Go'
    },
    // Pain points section
    painPoints: {
      title: 'Sound Familiar?',
      items: {
        expensive: {
          title: 'High Subscription Costs',
          desc: 'Paying for multiple AI subscriptions that add up every month'
        },
        complex: {
          title: 'Account Chaos',
          desc: 'Managing scattered accounts and API keys across different platforms'
        },
        unstable: {
          title: 'Service Interruptions',
          desc: 'Single accounts hitting rate limits and disrupting your workflow'
        },
        noControl: {
          title: 'No Usage Control',
          desc: "Can't track where your money goes or limit team member usage"
        }
      }
    },
    // Solutions section
    solutions: {
      title: 'We Solve These Problems',
      subtitle: 'Three simple steps to stress-free AI access'
    },
    features: {
      unifiedGateway: 'One-Click Access',
      unifiedGatewayDesc: 'Get a single API key to call all connected AI models. No separate applications needed.',
      multiAccount: 'Always Reliable',
      multiAccountDesc: 'Smart routing across multiple upstream accounts with automatic failover. Say goodbye to errors.',
      balanceQuota: 'Pay What You Use',
      balanceQuotaDesc: 'Usage-based billing with quota limits. Full visibility into team consumption.'
    },
    // Comparison section
    comparison: {
      title: 'Why Choose Us?',
      headers: {
        feature: 'Comparison',
        official: 'Official Subscriptions',
        us: 'Our Platform'
      },
      items: {
        pricing: {
          feature: 'Pricing',
          official: 'Fixed monthly fee, pay even if unused',
          us: 'Pay only for what you use'
        },
        models: {
          feature: 'Model Selection',
          official: 'Single provider only',
          us: 'Switch between models freely'
        },
        management: {
          feature: 'Account Management',
          official: 'Manage each service separately',
          us: 'Unified key, one dashboard'
        },
        stability: {
          feature: 'Stability',
          official: 'Single account rate limits',
          us: 'Multi-account pool, auto-failover'
        },
        control: {
          feature: 'Usage Control',
          official: 'Not available',
          us: 'Quotas & detailed analytics'
        }
      }
    },
    providers: {
      title: 'Supported AI Models',
      description: 'One API, Multiple Choices',
      supported: 'Supported',
      soon: 'Soon',
      claude: 'Claude',
      gemini: 'Gemini',
      antigravity: 'Antigravity',
      more: 'More'
    },
    // CTA section
    cta: {
      title: 'Ready to Get Started?',
      description: 'Sign up now and get free trial credits to experience seamless AI access',
      button: 'Sign Up Free'
    },
    footer: {
      allRightsReserved: 'All rights reserved.'
    }
  },

  // Key Usage Query Page
  keyUsage: {
    title: 'API Key Usage',
    subtitle: 'Enter your API Key to view real-time spending and usage status',
    placeholder: 'sk-ant-mirror-xxxxxxxxxxxx',
    query: 'Query',
    querying: 'Querying...',
    privacyNote: 'Your Key is processed locally in the browser and will not be stored',
    dateRange: 'Date Range:',
    dateRangeToday: 'Today',
    dateRange7d: '7 Days',
    dateRange30d: '30 Days',
    dateRange90d: '90 Days',
    dateRangeCustom: 'Custom',
    apply: 'Apply',
    used: 'Used',
    detailInfo: 'Detail Information',
    tokenStats: 'Token Statistics',
    dailyDetail: 'Daily Detail',
    modelStats: 'Model Usage Statistics',
    // Table headers
    date: 'Date',
    model: 'Model',
    requests: 'Requests',
    inputTokens: 'Input Tokens',
    outputTokens: 'Output Tokens',
    cacheCreationTokens: 'Cache Creation',
    cacheReadTokens: 'Cache Read',
    cacheWriteTokens: 'Cache Write',
    totalTokens: 'Total Tokens',
    cost: 'Cost',
    // Status
    quotaMode: 'Key Quota Mode',
    walletBalance: 'Wallet Balance',
    // Ring card titles
    totalQuota: 'Total Quota',
    limit5h: '5-Hour Limit',
    limitDaily: 'Daily Limit',
    limit7d: '7-Day Limit',
    limitWeekly: 'Weekly Limit',
    limitMonthly: 'Monthly Limit',
    // Detail rows
    remainingQuota: 'Remaining Quota',
    expiresAt: 'Expires At',
    todayExpires: '(expires today)',
    daysLeft: '({days} days)',
    usedQuota: 'Used Quota',
    resetNow: 'Resetting soon',
    subscriptionType: 'Subscription Type',
    billingType: 'Billing Type',
    subscriptionExpires: 'Subscription Expires',
    // Usage stat cells
    todayRequests: 'Today Requests',
    todayInputTokens: 'Today Input',
    todayOutputTokens: 'Today Output',
    todayTokens: 'Today Tokens',
    todayCacheCreation: 'Today Cache Creation',
    todayCacheRead: 'Today Cache Read',
    todayCost: 'Today Cost',
    rpmTpm: 'RPM / TPM',
    totalRequests: 'Total Requests',
    totalInputTokens: 'Total Input',
    totalOutputTokens: 'Total Output',
    totalTokensLabel: 'Total Tokens',
    totalCacheCreation: 'Total Cache Creation',
    totalCacheRead: 'Total Cache Read',
    totalCost: 'Total Cost',
    avgDuration: 'Avg Duration',
    // Messages
    enterApiKey: 'Please enter an API Key',
    querySuccess: 'Query successful',
    queryFailed: 'Query failed',
    queryFailedRetry: 'Query failed, please try again later',
    noDailyUsage: 'No daily usage data',
    // API docs
    api: {
      title: 'API Access',
      description: 'Call the endpoint below with the same API Key to pull this page\'s usage data into scripts, dashboards or other systems. Responses are JSON; amounts are in USD.',
      endpoint: 'Endpoint',
      auth: 'Authentication',
      authNote: 'Send the API Key in the Authorization header (Bearer scheme), or use the x-api-key header instead.',
      params: 'Query parameters (all optional)',
      paramStartDate: 'Start date for model_stats, YYYY-MM-DD; defaults to 30 days ago',
      paramEndDate: 'End date for model_stats (inclusive), YYYY-MM-DD; defaults to today',
      paramDays: 'How many recent days daily_usage returns, 1–90; defaults to 30',
      paramTimezone: 'Timezone for daily_usage, an IANA name such as Asia/Shanghai',
      example: 'Example request',
      response: 'Main response fields',
      fieldStatus: 'Current key status and whether it is usable',
      fieldUsage: 'Today / all-time usage: requests, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, total_tokens, cost (standard price)',
      fieldRate: 'Current requests / tokens per minute',
      fieldDaily: 'Daily breakdown: date, requests, token counts, cost (standard price)',
      fieldModels: 'Per-model usage and cost (standard price) for the selected date range',
      recordsTitle: 'Request records endpoint',
      recordsDescription: 'Returns every request made with this key, newest first and paginated, each with its request-provenance result: the upstream account that served it when matched, or "unmatched" otherwise.',
      paramPage: 'Page number starting at 1; defaults to 1',
      paramPageSize: 'Records per page, 1–100; defaults to 20',
      paramRecordsRange: 'Optional date range, YYYY-MM-DD (both days inclusive); omit for all records',
      paramRecordsTimezone: 'Timezone used to read the date range, an IANA name such as Asia/Shanghai',
      fieldRecordItems: 'Request records: created_at, model, input_tokens, output_tokens, cache_creation_tokens, cache_read_tokens, cost (standard price), duration_ms',
      fieldRecordProvenance: 'Provenance: status is matched (with account_label, masked_email), unmatched, pending (upstream data not synced up to that time yet) or disabled',
      fieldRecordPaging: 'Total records and total pages',
      fieldRecordAsOf: 'Time up to which upstream provenance data has been synced',
      copy: 'Copy',
    },
    records: {
      title: 'Request Records',
      total: '{count} total',
      syncedTo: 'Provenance synced to {time}',
      pageSize: 'Page size',
      perPage: '{n} / page',
      refresh: 'Refresh',
      empty: 'No requests in the selected range',
      loadFailed: 'Failed to load request records. Please try again later.',
      time: 'Time',
      model: 'Model',
      input: 'Input',
      output: 'Output',
      cacheWrite: 'Cache write',
      cacheRead: 'Cache read',
      cost: 'Cost',
      duration: 'Duration',
      account: 'Account',
      unmatched: 'Unmatched',
      pending: 'Pending sync',
      unknownAccount: 'Unknown account',
      page: 'Page {page} / {pages}',
      prev: 'Previous',
      next: 'Next',
    },
    hub: {
      title: 'Account Pool · Request Provenance',
      subtitle: 'Status and usage windows of the Anthropic upstream account pool, and which upstream account served each request of an API key',
      noticeTitle: 'Not every group or request can be traced',
      noticeBody: 'Only groups connected to a provenance data source can be traced to a specific upstream account. Requests from other groups, or requests outside the sync window or not yet reported by the upstream, show as "Unmatched". The account pool also lists only accounts from traceable channels.',
    },
    tabs: {
      usage: 'API Key Usage',
      pool: 'Account Pool',
      provenance: 'Request Provenance',
    },
    trace: {
      pageTitle: 'Request Provenance',
      pageSubtitle: 'Enter your API Key to see every request you made and which upstream account served it',
      emptyHint: 'Enter your API Key and click Query to see request records and serving accounts',
      rangeAll: 'All',
    },
    provenance: {
      pageTitle: 'Account Pool',
      pageSubtitle: 'Status, scheduling and usage windows of the upstream account pool, synced periodically',
      title: 'Accounts',
      total: '{count} total',
      defaultSort: 'Normal first · ID descending within status',
      name: 'Name',
      accountId: 'Account ID',
      platformType: 'Platform / Type',
      status: 'Status',
      schedule: 'Scheduling',
      usageWindows: 'Usage Windows',
      createdAt: 'Created',
      all: 'All',
      search: 'Search name, email or ID',
      refresh: 'Refresh',
      sampledAt: 'Sampled at {time}',
      stale: 'The upstream is temporarily unavailable; showing the last data fetched.',
      loadFailed: 'Failed to load request provenance data. Please try again later.',
      notConfigured: 'Request provenance is not configured',
      empty: 'No matching accounts',
      prev: 'Previous',
      next: 'Next',
      page: 'Page {page} / {pages}',
      scheduleOn: 'Scheduling on',
      scheduleOff: 'Scheduling off',
      states: {
        normal: 'Normal',
        limited: 'Rate limited',
        restricted: 'Restricted',
      },
    },
  },

  // Key Standard Usage Query Page (standard cost only, no login)
  keyStandardUsage: {
    title: 'API Key Standard Usage',
    subtitle: 'Enter your API Key to view usage and cost at standard model pricing',
    badge: 'Standard Pricing',
    standardCost: 'Standard Cost',
    todayStandardCost: 'Today Standard Cost',
    rangeStandardCost: 'Selected Range Standard Cost',
    totalStandardCost: 'Total Standard Cost',
    requestsCount: '{count} requests',
    note: 'Standard cost is calculated at official model prices without group rate multipliers. It is for usage reference only and is not the amount actually charged.',
  },

  // Setup Wizard
  setup: {
    title: 'Sub2API Setup',
    description: 'Configure your Sub2API instance',
    database: {
      title: 'Database Configuration',
      description: 'Connect to your PostgreSQL database',
      host: 'Host',
      port: 'Port',
      username: 'Username',
      password: 'Password',
      databaseName: 'Database Name',
      sslMode: 'SSL Mode',
      passwordPlaceholder: 'Password',
      ssl: {
        disable: 'Disable',
        require: 'Require',
        verifyCa: 'Verify CA',
        verifyFull: 'Verify Full'
      }
    },
    redis: {
      title: 'Redis Configuration',
      description: 'Connect to your Redis server',
      host: 'Host',
      port: 'Port',
      username: 'Username (optional)',
      password: 'Password (optional)',
      database: 'Database',
      usernamePlaceholder: 'Leave empty for default user',
      passwordPlaceholder: 'Password',
      enableTls: 'Enable TLS',
      enableTlsHint: 'Use TLS when connecting to Redis (public CA certs)'
    },
    admin: {
      title: 'Admin Account',
      description: 'Create your administrator account',
      email: 'Email',
      password: 'Password',
      confirmPassword: 'Confirm Password',
      passwordPlaceholder: 'Min 8 characters',
      confirmPasswordPlaceholder: 'Confirm password',
      passwordMismatch: 'Passwords do not match'
    },
    ready: {
      title: 'Ready to Install',
      description: 'Review your configuration and complete setup',
      database: 'Database',
      redis: 'Redis',
      adminEmail: 'Admin Email'
    },
    status: {
      testing: 'Testing...',
      success: 'Connection Successful',
      testConnection: 'Test Connection',
      installing: 'Installing...',
      completeInstallation: 'Complete Installation',
      completed: 'Installation completed!',
      redirecting: 'Redirecting to login page...',
      restarting: 'Service is restarting, please wait...',
      timeout: 'Service restart is taking longer than expected. Please refresh the page manually.'
    }
  },

  // Common
}
