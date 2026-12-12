<template>
  <div class="ku-shell min-h-screen bg-gray-50 dark:bg-dark-950">
    <div class="ku-shell__glow pointer-events-none fixed inset-0" aria-hidden="true"></div>

    <div class="rx-stage relative mx-auto flex min-h-screen max-w-[1180px] flex-col px-4 md:px-6 lg:px-8">
      <!-- 极光背景层（同充值页） -->
      <div class="rx-aurora" aria-hidden="true">
        <span class="rx-aurora__blob rx-aurora__blob--1"></span>
        <span class="rx-aurora__blob rx-aurora__blob--2"></span>
        <span class="rx-aurora__blob rx-aurora__blob--3"></span>
        <span class="rx-aurora__grid"></span>
        <span class="rx-aurora__grain"></span>
      </div>

      <!-- 顶栏 -->
      <header class="ku-topbar">
        <router-link to="/home" class="ku-brand">
          <span class="ku-brand__logo">
            <img :src="siteLogo || '/logo.svg'" alt="Logo" />
          </span>
          <span class="ku-brand__name">{{ siteName }}</span>
        </router-link>
        <div class="flex items-center gap-2">
          <LocaleSwitcher />
          <a
            v-if="docUrl"
            :href="docUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="ku-icon-btn"
            :title="t('home.viewDocs')"
          >
            <Icon name="book" size="md" />
          </a>
          <button
            type="button"
            class="ku-icon-btn"
            :title="isDark ? t('home.switchToLight') : t('home.switchToDark')"
            @click="toggleTheme"
          >
            <Icon v-if="isDark" name="sun" size="md" />
            <Icon v-else name="moon" size="md" />
          </button>
        </div>
      </header>

      <main class="flex-1 space-y-6 pb-12">
        <!-- 同级 tab：API Key 用量查询 / 请求溯源（同充值页 rx-tabs） -->
        <div
          class="rx-tabs ku-page-tabs rx-rise"
          role="tablist"
          :style="{ '--rx-tab-count': pageTabs.length, '--rx-tab-index': pageTabIndex, '--rx-i': 0 }"
        >
          <span class="rx-tabs__pill" aria-hidden="true"></span>
          <button
            v-for="tab in pageTabs"
            :key="tab.key"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.key"
            class="rx-tabs__tab"
            :class="{ 'is-active': activeTab === tab.key }"
            :data-testid="`page-tab-${tab.key}`"
            @click="setActiveTab(tab.key)"
          >{{ tab.label }}</button>
        </div>

        <!-- 页面标题 -->
        <div class="rx-rise" style="--rx-i: 0">
          <h1 class="ku-title">{{ pageHeading.title }}</h1>
          <p class="ku-subtitle">{{ pageHeading.subtitle }}</p>
        </div>

        <!-- 账号池 -->
        <ProvenanceAccounts v-if="activeTab === 'pool'" />

        <!-- 请求溯源：输入 Key，分页查看自己的请求记录，并比对出上游承载账号 -->
        <template v-else-if="activeTab === 'provenance'">
          <section class="rx-glass rx-panel rx-rise" style="--rx-i: 2">
            <header class="rx-section-head">
              <span class="rx-section-head__index">01</span>
              <h2 class="rx-section-head__title">API Key</h2>
            </header>
            <div class="ku-trace-form">
              <label class="ku-field ku-trace-form__field" :class="{ 'is-filled': apiKey !== '' }">
                <span class="ku-field__icon" aria-hidden="true">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2" /><path d="M7 11V7a5 5 0 0 1 10 0v4" />
                  </svg>
                </span>
                <input
                  v-model="apiKey"
                  :type="keyVisible ? 'text' : 'password'"
                  :placeholder="t('keyUsage.placeholder')"
                  autocomplete="off"
                  spellcheck="false"
                  class="ku-field__input"
                  data-testid="trace-key-input"
                  @keydown.enter="queryTrace"
                />
                <button type="button" class="ku-field__toggle" @click.prevent="keyVisible = !keyVisible">
                  <svg v-if="!keyVisible" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24" />
                    <line x1="1" y1="1" x2="23" y2="23" />
                  </svg>
                  <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" /><circle cx="12" cy="12" r="3" />
                  </svg>
                </button>
                <span class="ku-field__line" aria-hidden="true"></span>
              </label>
              <button type="button" class="rx-cta ku-trace-form__cta" data-testid="trace-query" @click="queryTrace">
                <span class="rx-cta__shine" aria-hidden="true"></span>
                <span class="rx-cta__content">
                  {{ t('keyUsage.query') }}
                  <svg class="rx-cta__arrow" viewBox="0 0 20 20" fill="none" aria-hidden="true"><path d="M4 10h11m0 0l-4.5-4.5M15 10l-4.5 4.5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
                </span>
              </button>
            </div>
            <div class="ku-trace-range">
              <span class="ku-trace-range__label">{{ t('keyUsage.dateRange').replace(/[:：]\s*$/, '') }}</span>
              <div
                class="rx-tabs ku-tabs-sm"
                role="tablist"
                :style="{ '--rx-tab-count': traceRanges.length, '--rx-tab-index': traceRangeIndex }"
              >
                <span class="rx-tabs__pill" aria-hidden="true"></span>
                <button
                  v-for="range in traceRanges"
                  :key="range.key"
                  type="button"
                  role="tab"
                  :aria-selected="traceRange === range.key"
                  class="rx-tabs__tab"
                  :class="{ 'is-active': traceRange === range.key }"
                  @click="traceRange = range.key"
                >{{ range.label }}</button>
              </div>
            </div>
            <p class="ku-privacy">{{ t('keyUsage.privacyNote') }}</p>
          </section>

          <KeyRequestRecords
            v-if="traceKey"
            :api-key="traceKey"
            :start-date="traceDates.start"
            :end-date="traceDates.end"
            :timezone="traceDates.timezone"
            section-index="02"
          />
          <div v-else class="rx-glass rx-empty rx-rise" style="--rx-i: 3">
            <span class="rx-empty__orb" aria-hidden="true"></span>
            <p>{{ t('keyUsage.trace.emptyHint') }}</p>
          </div>

          <!-- 请求记录接口说明 -->
          <section class="rx-glass rx-panel rx-rise" style="--rx-i: 15" data-testid="records-api-docs">
            <header class="rx-section-head">
              <span class="rx-section-head__index">{{ traceKey ? '03' : '02' }}</span>
              <h2 class="rx-section-head__title">{{ t('keyUsage.api.recordsTitle') }}</h2>
              <span class="rx-section-head__hint">GET</span>
            </header>
            <p class="ku-api__desc">{{ t('keyUsage.api.recordsDescription') }}</p>
            <div class="ku-api__block">
              <p class="ku-api__label">{{ t('keyUsage.api.auth') }}</p>
              <div class="ku-code ku-code--inline">
                <code>Authorization: Bearer &lt;API_KEY&gt;</code>
              </div>
              <p class="ku-api__note">{{ t('keyUsage.api.authNote') }}</p>
            </div>
            <div class="ku-api__block">
              <p class="ku-api__label">{{ t('keyUsage.api.endpoint') }}</p>
              <div class="ku-code ku-code--inline" data-testid="records-endpoint">
                <code><span class="ku-code__verb">GET</span> {{ recordsEndpoint }}</code>
                <button type="button" class="ku-code__copy" @click="copyToClipboard(recordsEndpoint)">
                  {{ t('keyUsage.api.copy') }}
                </button>
              </div>
            </div>
            <div class="ku-api__block">
              <p class="ku-api__label">{{ t('keyUsage.api.params') }}</p>
              <ul class="ku-rows ku-rows--compact">
                <li v-for="param in recordsParams" :key="param.name" class="ku-row ku-row--param">
                  <code class="ku-param__name">{{ param.name }}</code>
                  <p class="ku-param__desc">{{ param.desc }}</p>
                </li>
              </ul>
            </div>
            <div class="ku-api__block">
              <p class="ku-api__label">{{ t('keyUsage.api.example') }}</p>
              <div class="ku-code">
                <pre><code>{{ recordsCurlExample }}</code></pre>
                <button type="button" class="ku-code__copy" @click="copyToClipboard(recordsCurlExample)">
                  {{ t('keyUsage.api.copy') }}
                </button>
              </div>
            </div>
            <div class="ku-api__block">
              <p class="ku-api__label">{{ t('keyUsage.api.response') }}</p>
              <ul class="ku-rows ku-rows--compact">
                <li v-for="field in recordsFields" :key="field.name" class="ku-row ku-row--param">
                  <code class="ku-param__name">{{ field.name }}</code>
                  <p class="ku-param__desc">{{ field.desc }}</p>
                </li>
              </ul>
            </div>
          </section>
        </template>

        <template v-else>

        <!-- 首屏：全息卡（同充值页余额卡），卡面展示今日费用 -->
        <section class="rx-rise" style="--rx-i: 1">
          <div
            ref="stageRef"
            class="rx-card-stage"
            @pointermove="onPointerMove"
            @pointerleave="onPointerLeave"
          >
            <div class="rx-card" :style="cardStyle">
              <div class="rx-card__holo" aria-hidden="true"></div>
              <div class="rx-card__sheen" aria-hidden="true"></div>
              <div class="rx-card__body">
                <div class="rx-card__brand-row">
                  <span class="rx-card__chip" aria-hidden="true"><i></i><i></i><i></i></span>
                  <span class="rx-card__brand">{{ siteName }}</span>
                </div>

                <div class="rx-card__balance">
                  <span class="rx-card__label">{{ t('keyUsage.todayCost') }}</span>
                  <span class="rx-card__amount" data-testid="hero-amount">
                    <span class="rx-card__currency">$</span>{{ heroAmountText }}
                  </span>
                </div>

                <div class="rx-card__foot">
                  <span class="rx-card__holder">
                    <span
                      class="ku-status-dot"
                      :class="!statusInfo || statusInfo.isActive ? 'is-ok' : 'is-bad'"
                      aria-hidden="true"
                    ></span>
                    <template v-if="statusInfo">{{ statusInfo.statusText }}</template>
                    <template v-else>API KEY</template>
                  </span>
                  <span class="rx-card__serial">{{ maskedKey }}</span>
                </div>
              </div>
            </div>
          </div>
        </section>

        <!-- 左右两栏等高：grid 默认 stretch，左栏两个面板平分高度，右栏小票撑满 -->
        <div class="grid gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
          <!-- 左栏：查询条件 -->
          <div class="ku-col min-w-0">
            <section class="rx-glass rx-panel rx-rise ku-col__fill" style="--rx-i: 2">
              <header class="rx-section-head">
                <span class="rx-section-head__index">01</span>
                <h2 class="rx-section-head__title">API Key</h2>
              </header>

              <label class="ku-field" :class="{ 'is-filled': apiKey !== '' }">
                <span class="ku-field__icon" aria-hidden="true">
                  <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <rect x="3" y="11" width="18" height="11" rx="2" ry="2" /><path d="M7 11V7a5 5 0 0 1 10 0v4" />
                  </svg>
                </span>
                <input
                  v-model="apiKey"
                  :type="keyVisible ? 'text' : 'password'"
                  :placeholder="t('keyUsage.placeholder')"
                  autocomplete="off"
                  spellcheck="false"
                  class="ku-field__input"
                  @keydown.enter="queryKey"
                />
                <button
                  type="button"
                  class="ku-field__toggle"
                  @click.prevent="keyVisible = !keyVisible"
                >
                  <svg v-if="!keyVisible" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M17.94 17.94A10.07 10.07 0 0 1 12 20c-7 0-11-8-11-8a18.45 18.45 0 0 1 5.06-5.94M9.9 4.24A9.12 9.12 0 0 1 12 4c7 0 11 8 11 8a18.5 18.5 0 0 1-2.16 3.19m-6.72-1.07a3 3 0 1 1-4.24-4.24" />
                    <line x1="1" y1="1" x2="23" y2="23" />
                  </svg>
                  <svg v-else viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                    <path d="M1 12s4-8 11-8 11 8 11 8-4 8-11 8-11-8-11-8z" /><circle cx="12" cy="12" r="3" />
                  </svg>
                </button>
                <span class="ku-field__line" aria-hidden="true"></span>
              </label>
              <p class="ku-privacy">{{ t('keyUsage.privacyNote') }}</p>
            </section>

            <section class="rx-glass rx-panel rx-rise ku-col__fill" style="--rx-i: 3">
              <header class="rx-section-head">
                <span class="rx-section-head__index">02</span>
                <h2 class="rx-section-head__title">{{ t('keyUsage.dateRange').replace(/[:：]\s*$/, '') }}</h2>
              </header>
              <div
                class="rx-tabs"
                role="tablist"
                :style="{ '--rx-tab-count': dateRanges.length, '--rx-tab-index': rangeIndex }"
              >
                <span class="rx-tabs__pill" aria-hidden="true"></span>
                <button
                  v-for="range in dateRanges"
                  :key="range.key"
                  type="button"
                  role="tab"
                  :aria-selected="currentRange === range.key"
                  class="rx-tabs__tab"
                  :class="{ 'is-active': currentRange === range.key }"
                  @click="setDateRange(range.key)"
                >{{ range.label }}</button>
              </div>
              <div v-if="currentRange === 'custom'" class="ku-custom-range">
                <input v-model="customStartDate" type="date" class="ku-date" />
                <span class="ku-custom-range__sep">—</span>
                <input v-model="customEndDate" type="date" class="ku-date" />
                <button type="button" class="ku-apply" @click="queryKey">{{ t('keyUsage.apply') }}</button>
              </div>
            </section>
          </div>

          <!-- 右栏：详细信息小票 + 查询按钮 -->
          <aside class="ku-col">
            <div class="rx-glass rx-receipt rx-rise ku-col__fill" style="--rx-i: 4">
              <header class="rx-receipt__head">
                <span class="rx-section-head__index">03</span>
                <div class="min-w-0 flex-1">
                  <p class="rx-receipt__eyebrow">{{ t('keyUsage.detailInfo') }}</p>
                  <p class="rx-receipt__account">{{ maskedKey }}</p>
                </div>
              </header>

              <div v-if="resultData && receiptRows.length > 0" class="rx-receipt__rows">
                <div v-for="(row, i) in receiptRows" :key="i" class="rx-row">
                  <span>{{ row.label }}</span>
                  <span class="rx-row__strong" :class="row.valueClass">{{ row.value }}</span>
                </div>
              </div>
              <p v-else class="ku-receipt-empty">{{ t('keyUsage.subtitle') }}</p>

              <div class="rx-receipt__perf ku-receipt__bottom" aria-hidden="true"></div>

              <button
                type="button"
                class="rx-cta"
                :disabled="isQuerying"
                @click="queryKey"
              >
                <span class="rx-cta__shine" aria-hidden="true"></span>
                <span v-if="isQuerying" class="rx-cta__content">
                  <span class="rx-cta__spinner" aria-hidden="true"></span>
                  {{ t('keyUsage.querying') }}
                </span>
                <span v-else class="rx-cta__content">
                  {{ t('keyUsage.query') }}
                  <svg class="rx-cta__arrow" viewBox="0 0 20 20" fill="none" aria-hidden="true"><path d="M4 10h11m0 0l-4.5-4.5M15 10l-4.5 4.5" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" /></svg>
                </span>
              </button>
            </div>
          </aside>
        </div>

        <!-- 加载骨架 -->
        <div v-if="showResults && showLoading" class="rx-skeleton" aria-busy="true">
          <div class="grid grid-cols-2 gap-4 md:grid-cols-4">
            <span v-for="n in 4" :key="n" class="rx-skeleton__panel h-24"></span>
          </div>
          <span class="rx-skeleton__panel h-48"></span>
        </div>

        <!-- 查询结果 -->
        <template v-else-if="showResults && resultData">
          <!-- 额度环形卡（仅 Key 设置了总额度 / 速率限制时出现） -->
          <div v-if="ringItems.length > 0" :class="ringGridClass">
            <div
              v-for="(ring, i) in ringItems"
              :key="i"
              class="rx-glass rx-panel rx-rise"
              :style="{ '--rx-i': i + 5 }"
            >
              <header class="rx-section-head">
                <span class="rx-section-head__index">{{ String(i + 4).padStart(2, '0') }}</span>
                <h2 class="rx-section-head__title">{{ ring.title }}</h2>
                <span v-if="ring.resetAt && formatResetTime(ring.resetAt)" class="rx-section-head__hint">⟳ {{ formatResetTime(ring.resetAt) }}</span>
              </header>
              <div class="flex justify-center">
                <div class="relative">
                  <svg class="h-44 w-44" viewBox="0 0 160 160">
                    <circle cx="80" cy="80" r="68" fill="none" class="ku-ring-track" stroke-width="10" />
                    <circle
                      class="progress-ring"
                      cx="80" cy="80" r="68" fill="none"
                      :stroke="`url(#ring-grad-${i})`"
                      stroke-width="10" stroke-linecap="round"
                      :stroke-dasharray="CIRCUMFERENCE.toFixed(2)"
                      :stroke-dashoffset="getRingOffset(ring)"
                    />
                    <defs>
                      <linearGradient :id="`ring-grad-${i}`" x1="0%" y1="0%" x2="100%" y2="100%">
                        <stop offset="0%" :stop-color="RING_GRADIENTS[i % 4].from" />
                        <stop offset="100%" :stop-color="RING_GRADIENTS[i % 4].to" />
                      </linearGradient>
                    </defs>
                  </svg>
                  <div class="absolute inset-0 flex flex-col items-center justify-center">
                    <span class="ku-ring__big">{{ displayPcts[i] ?? 0 }}%</span>
                    <span class="ku-ring__label">{{ t('keyUsage.used') }}</span>
                    <span class="ku-ring__amount">{{ ring.amount }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Token 统计：玻璃指标片（同仪表盘 / 充值体系的 rx-metric） -->
          <section v-if="metricTiles.length > 0" class="space-y-4">
            <header class="rx-section-head ku-section-head--bare rx-rise" style="--rx-i: 7">
              <span class="rx-section-head__index">{{ sectionNo.stats }}</span>
              <h2 class="rx-section-head__title">{{ t('keyUsage.tokenStats') }}</h2>
              <span class="rx-section-head__hint">{{ t('keyUsage.dateRangeToday') }}</span>
            </header>
            <div class="grid grid-cols-2 gap-4 md:grid-cols-4">
              <article
                v-for="(metric, i) in metricTiles"
                :key="metric.label"
                class="rx-glass rx-metric rx-rise ku-metric"
                :style="{ '--rx-i': i + 8 }"
              >
                <span class="rx-metric__index">{{ String(i + 1).padStart(2, '0') }}</span>
                <p class="rx-metric__label">{{ metric.label }}</p>
                <p class="rx-metric__value">{{ metric.value }}</p>
                <p class="rx-metric__hint">{{ metric.hint }}</p>
              </article>
            </div>
          </section>

          <!-- 按日明细：订单页式的行卡片 -->
          <section v-if="showDailyUsage" class="rx-glass rx-panel rx-rise" style="--rx-i: 12">
            <header class="rx-section-head ku-head-wrap">
              <span class="rx-section-head__index">{{ sectionNo.daily }}</span>
              <h2 class="rx-section-head__title">{{ t('keyUsage.dailyDetail') }}</h2>
              <div
                class="rx-tabs ku-tabs-sm"
                role="tablist"
                :style="{ '--rx-tab-count': dailyUsageOptions.length, '--rx-tab-index': dailyIndex }"
              >
                <span class="rx-tabs__pill" aria-hidden="true"></span>
                <button
                  v-for="option in dailyUsageOptions"
                  :key="option.value"
                  type="button"
                  role="tab"
                  :aria-selected="dailyUsageDays === option.value"
                  class="rx-tabs__tab"
                  :class="{ 'is-active': dailyUsageDays === option.value }"
                  @click="setDailyUsageDays(option.value)"
                >{{ option.label }}</button>
              </div>
            </header>
            <template v-if="dailyUsageRows.length > 0">
              <div class="ku-rows__caption" aria-hidden="true">
                <span>{{ t('keyUsage.date') }}</span>
                <span>{{ t('keyUsage.cost') }}</span>
              </div>
              <ul class="ku-rows">
                <li
                  v-for="(row, index) in dailyUsageRows"
                  :key="row.date"
                  class="ku-row"
                  :style="{ '--rx-i': index }"
                >
                  <div class="ku-row__main">
                    <p class="ku-row__title">{{ row.date }}</p>
                    <p class="ku-row__meta">
                      <span>{{ t('keyUsage.requests') }} <b>{{ fmtNum(row.requests) }}</b></span>
                      <span>{{ t('keyUsage.inputTokens') }} <b>{{ fmtNum(row.input_tokens) }}</b></span>
                      <span>{{ t('keyUsage.outputTokens') }} <b>{{ fmtNum(row.output_tokens) }}</b></span>
                      <span>{{ t('keyUsage.cacheReadTokens') }} <b>{{ fmtNum(row.cache_read_tokens) }}</b></span>
                      <span>{{ t('keyUsage.cacheWriteTokens') }} <b>{{ fmtNum(row.cache_write_tokens) }}</b></span>
                    </p>
                  </div>
                  <p class="ku-row__amount">{{ usd(row.actual_cost != null ? row.actual_cost : row.cost) }}</p>
                </li>
              </ul>
            </template>
            <div v-else class="rx-empty">
              <span class="rx-empty__orb" aria-hidden="true"></span>
              <p>{{ t('keyUsage.noDailyUsage') }}</p>
            </div>
          </section>

          <!-- 模型用量统计：同样的行卡片 -->
          <section v-if="modelStats.length > 0" class="rx-glass rx-panel rx-rise" style="--rx-i: 13">
            <header class="rx-section-head">
              <span class="rx-section-head__index">{{ sectionNo.models }}</span>
              <h2 class="rx-section-head__title">{{ t('keyUsage.modelStats') }}</h2>
            </header>
            <div class="ku-rows__caption" aria-hidden="true">
              <span>{{ t('keyUsage.model') }}</span>
              <span>{{ t('keyUsage.cost') }}</span>
            </div>
            <ul class="ku-rows">
              <li
                v-for="(m, index) in modelStats"
                :key="index"
                class="ku-row"
                :style="{ '--rx-i': index }"
              >
                <div class="ku-row__main">
                  <p class="ku-row__title ku-row__title--mono">{{ m.model || '-' }}</p>
                  <p class="ku-row__meta">
                    <span>{{ t('keyUsage.requests') }} <b>{{ fmtNum(m.requests) }}</b></span>
                    <span>{{ t('keyUsage.inputTokens') }} <b>{{ fmtNum(m.input_tokens) }}</b></span>
                    <span>{{ t('keyUsage.outputTokens') }} <b>{{ fmtNum(m.output_tokens) }}</b></span>
                    <span>{{ t('keyUsage.cacheCreationTokens') }} <b>{{ fmtNum(m.cache_creation_tokens) }}</b></span>
                    <span>{{ t('keyUsage.cacheReadTokens') }} <b>{{ fmtNum(m.cache_read_tokens) }}</b></span>
                    <span>{{ t('keyUsage.totalTokens') }} <b>{{ fmtNum(m.total_tokens) }}</b></span>
                  </p>
                </div>
                <p class="ku-row__amount">{{ usd(m.actual_cost != null ? m.actual_cost : m.cost) }}</p>
              </li>
            </ul>
          </section>
        </template>

        <!-- 未查询时的空态 -->
        <div v-else class="rx-glass rx-empty rx-rise" style="--rx-i: 5">
          <span class="rx-empty__orb" aria-hidden="true"></span>
          <p>{{ t('keyUsage.subtitle') }}</p>
        </div>

        <!-- API 接口说明：在脚本 / 监控 / 其他系统里用同一个 Key 拉取本页数据 -->
        <section class="rx-glass rx-panel rx-rise" style="--rx-i: 14" data-testid="usage-api-docs">
          <header class="rx-section-head">
            <span class="rx-section-head__index">{{ sectionNo.api }}</span>
            <h2 class="rx-section-head__title">{{ t('keyUsage.api.title') }}</h2>
            <span class="rx-section-head__hint">GET</span>
          </header>
          <p class="ku-api__desc">{{ t('keyUsage.api.description') }}</p>

          <div class="ku-api__grid">
            <div class="ku-api__block">
              <p class="ku-api__label">{{ t('keyUsage.api.endpoint') }}</p>
              <div class="ku-code ku-code--inline">
                <code><span class="ku-code__verb">GET</span> {{ usageEndpoint }}</code>
                <button type="button" class="ku-code__copy" @click="copyToClipboard(usageEndpoint)">
                  {{ t('keyUsage.api.copy') }}
                </button>
              </div>
            </div>
            <div class="ku-api__block">
              <p class="ku-api__label">{{ t('keyUsage.api.auth') }}</p>
              <div class="ku-code ku-code--inline">
                <code>Authorization: Bearer &lt;API_KEY&gt;</code>
              </div>
              <p class="ku-api__note">{{ t('keyUsage.api.authNote') }}</p>
            </div>
          </div>

          <div class="ku-api__block">
            <p class="ku-api__label">{{ t('keyUsage.api.params') }}</p>
            <ul class="ku-rows ku-rows--compact">
              <li v-for="param in apiParams" :key="param.name" class="ku-row ku-row--param">
                <code class="ku-param__name">{{ param.name }}</code>
                <p class="ku-param__desc">{{ param.desc }}</p>
              </li>
            </ul>
          </div>

          <div class="ku-api__block">
            <p class="ku-api__label">{{ t('keyUsage.api.example') }}</p>
            <div class="ku-code">
              <pre><code>{{ curlExample }}</code></pre>
              <button type="button" class="ku-code__copy" @click="copyToClipboard(curlExample)">
                {{ t('keyUsage.api.copy') }}
              </button>
            </div>
          </div>

          <div class="ku-api__block">
            <p class="ku-api__label">{{ t('keyUsage.api.response') }}</p>
            <ul class="ku-rows ku-rows--compact">
              <li v-for="field in apiFields" :key="field.name" class="ku-row ku-row--param">
                <code class="ku-param__name">{{ field.name }}</code>
                <p class="ku-param__desc">{{ field.desc }}</p>
              </li>
            </ul>
          </div>

        </section>
        </template>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, inject, watch, onMounted, onUnmounted, nextTick } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores'
import LocaleSwitcher from '@/components/common/LocaleSwitcher.vue'
import ProvenanceAccounts from '@/components/keyUsage/ProvenanceAccounts.vue'
import KeyRequestRecords from '@/components/keyUsage/KeyRequestRecords.vue'
import { routerKey, routeLocationKey } from 'vue-router'
import Icon from '@/components/icons/Icon.vue'
import { buildGatewayUrl } from '@/api/client'
import { formatDateLocalInput } from '@/utils/format'
import { sanitizeUrl } from '@/utils/url'
import { useTweenedNumber } from '@/composables/useTweenedNumber'
import { useClipboard } from '@/composables/useClipboard'
import '@/styles/recharge-glass.css'

const { t, locale } = useI18n()
const appStore = useAppStore()

// ==================== Site Settings (same as HomeView) ====================

const siteName = computed(() => appStore.cachedPublicSettings?.site_name || appStore.siteName || 'Sub2API')
const siteLogo = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.site_logo || appStore.siteLogo || '', { allowRelative: true, allowDataUrl: true }))
const docUrl = computed(() => sanitizeUrl(appStore.cachedPublicSettings?.doc_url || appStore.docUrl || ''))

// ==================== Theme (same as HomeView) ====================

const isDark = ref(document.documentElement.classList.contains('dark'))

function toggleTheme() {
  isDark.value = !isDark.value
  document.documentElement.classList.toggle('dark', isDark.value)
  localStorage.setItem('theme', isDark.value ? 'dark' : 'light')
}


// ==================== Page Tabs ====================

type PageTab = 'usage' | 'pool' | 'provenance'

// inject 带默认值：单测里没有挂载路由时不报警告。tab 同步到 ?tab=，便于直接分享链接。
const router = inject(routerKey, null)
const route = inject(routeLocationKey, null)

const pageTabs = computed(() => [
  { key: 'usage' as const, label: t('keyUsage.tabs.usage') },
  { key: 'pool' as const, label: t('keyUsage.tabs.pool') },
  { key: 'provenance' as const, label: t('keyUsage.tabs.provenance') },
])
function tabFromQuery(raw: unknown): PageTab {
  return raw === 'pool' || raw === 'provenance' ? raw : 'usage'
}
// 请求溯源 tab 的地址是 /query?tab=provenance，其余 tab 仍在 /key-usage。
const PROVENANCE_PATH = '/query'
function tabFromRoute(): PageTab {
  if (route?.path === PROVENANCE_PATH) return 'provenance'
  return tabFromQuery(route?.query?.tab)
}
const activeTab = ref<PageTab>(tabFromRoute())
// 两个地址共用本组件，路由切换时实例会被复用，这里跟随地址同步当前 tab。
watch(() => [route?.path, route?.query?.tab], () => { activeTab.value = tabFromRoute() })
const pageHeading = computed(() => {
  if (activeTab.value === 'pool') return { title: t('keyUsage.provenance.pageTitle'), subtitle: t('keyUsage.provenance.pageSubtitle') }
  if (activeTab.value === 'provenance') return { title: t('keyUsage.trace.pageTitle'), subtitle: t('keyUsage.trace.pageSubtitle') }
  return { title: t('keyUsage.title'), subtitle: t('keyUsage.subtitle') }
})
const pageTabIndex = computed(() => Math.max(0, pageTabs.value.findIndex((tab) => tab.key === activeTab.value)))

function setActiveTab(tab: PageTab) {
  if (activeTab.value === tab) return
  activeTab.value = tab
  const query = { ...(route?.query || {}) }
  if (tab === 'usage') delete query.tab
  else query.tab = tab
  const path = tab === 'provenance' ? PROVENANCE_PATH : '/key-usage'
  router?.replace({ path, query }).catch(() => {})
}

// ==================== Key Query State ====================

const apiKey = ref('')
const keyVisible = ref(false)
const isQuerying = ref(false)
const showResults = ref(false)
const showLoading = ref(false)
const showDatePicker = ref(false)
// eslint-disable-next-line @typescript-eslint/no-explicit-any
const resultData = ref<any>(null)
const now = ref(new Date())
let resetTimer: ReturnType<typeof setInterval> | null = null

// ==================== Date Range State ====================

type DateRangeKey = 'today' | '7d' | '30d' | 'custom'
const currentRange = ref<DateRangeKey>('today')
const customStartDate = ref('')
const customEndDate = ref('')
const dailyUsageDays = ref<7 | 30 | 90>(30)

const dateRanges = computed(() => [
  { key: 'today' as const, label: t('keyUsage.dateRangeToday') },
  { key: '7d' as const, label: t('keyUsage.dateRange7d') },
  { key: '30d' as const, label: t('keyUsage.dateRange30d') },
  { key: 'custom' as const, label: t('keyUsage.dateRangeCustom') },
])

const dailyUsageOptions = computed(() => [
  { value: 7 as const, label: t('keyUsage.dateRange7d') },
  { value: 30 as const, label: t('keyUsage.dateRange30d') },
  { value: 90 as const, label: t('keyUsage.dateRange90d') },
])

const rangeIndex = computed(() => Math.max(0, dateRanges.value.findIndex((r) => r.key === currentRange.value)))
const dailyIndex = computed(() => Math.max(0, dailyUsageOptions.value.findIndex((o) => o.value === dailyUsageDays.value)))

function setDateRange(key: DateRangeKey) {
  currentRange.value = key
  // 范围选择器常驻显示；尚未输入 Key 时只记录选择，不触发查询。
  if (key !== 'custom' && apiKey.value.trim()) {
    queryKey()
  }
}

function getDateParams(): string {
  const now = new Date()
  const params = new URLSearchParams()

  if (currentRange.value === 'custom') {
    if (customStartDate.value && customEndDate.value) {
      params.set('start_date', customStartDate.value)
      params.set('end_date', customEndDate.value)
    }
  } else {
    const end = formatDateLocalInput(now)
    let start: string
    switch (currentRange.value) {
      case 'today': start = end; break
      case '7d': start = formatDateLocalInput(new Date(now.getTime() - 7 * 86400000)); break
      case '30d': start = formatDateLocalInput(new Date(now.getTime() - 30 * 86400000)); break
      default: start = formatDateLocalInput(new Date(now.getTime() - 30 * 86400000))
    }
    params.set('start_date', start)
    params.set('end_date', end)
  }
  params.set('days', String(dailyUsageDays.value))
  params.set('timezone', getBrowserTimezone())
  return params.toString()
}

function setDailyUsageDays(days: 7 | 30 | 90) {
  if (dailyUsageDays.value === days) return
  dailyUsageDays.value = days
  if (resultData.value && apiKey.value.trim()) {
    queryKey()
  }
}

// ==================== Ring Animation ====================

const CIRCUMFERENCE = 2 * Math.PI * 68
const RING_GRADIENTS = [
  { from: '#14b8a6', to: '#5eead4' },
  { from: '#6366F1', to: '#A5B4FC' },
  { from: '#10B981', to: '#6EE7B7' },
  { from: '#F59E0B', to: '#FCD34D' },
]

const ringAnimated = ref(false)
const displayPcts = ref<number[]>([])

interface RingItem {
  title: string
  pct: number
  amount: string
  isBalance?: boolean
  iconType: 'clock' | 'calendar' | 'dollar'
  resetAt?: string | null
}

function getRingOffset(ring: RingItem): number {
  if (!ringAnimated.value) return CIRCUMFERENCE
  if (ring.isBalance) return 0
  return CIRCUMFERENCE - (Math.min(ring.pct, 100) / 100) * CIRCUMFERENCE
}

function triggerRingAnimation(items: RingItem[]) {
  ringAnimated.value = false
  displayPcts.value = items.map(() => 0)

  nextTick(() => {
    requestAnimationFrame(() => {
      setTimeout(() => {
        ringAnimated.value = true

        // Animate percentage numbers
        const duration = 1000
        const startTime = performance.now()
        const targets = items.map(item => item.isBalance ? 0 : item.pct)

        function tick() {
          const elapsed = performance.now() - startTime
          const p = Math.min(elapsed / duration, 1)
          const ease = 1 - Math.pow(1 - p, 3)
          displayPcts.value = targets.map(target => Math.round(ease * target))
          if (p < 1) requestAnimationFrame(tick)
        }
        requestAnimationFrame(tick)
      }, 50)
    })
  })
}

// ==================== Computed Data ====================

const statusInfo = computed(() => {
  const data = resultData.value
  if (!data) return null

  if (data.mode === 'quota_limited') {
    const isValid = data.isValid !== false
    const statusMap: Record<string, string> = {
      active: 'Active',
      quota_exhausted: 'Quota Exhausted',
      expired: 'Expired',
    }
    return {
      label: t('keyUsage.quotaMode'),
      statusText: statusMap[data.status] || data.status || 'Unknown',
      isActive: isValid && data.status === 'active',
    }
  }

  return {
    label: data.planName || t('keyUsage.walletBalance'),
    statusText: 'Active',
    isActive: true,
  }
})

const ringItems = computed<RingItem[]>(() => {
  const data = resultData.value
  if (!data) return []

  const items: RingItem[] = []

  if (data.mode === 'quota_limited') {
    if (data.quota) {
      const pct = data.quota.limit > 0 ? Math.min(Math.round((data.quota.used / data.quota.limit) * 100), 100) : 0
      items.push({ title: t('keyUsage.totalQuota'), pct, amount: `${usd(data.quota.used)} / ${usd(data.quota.limit)}`, iconType: 'dollar' })
    }
    if (data.rate_limits) {
      const windowLabels: Record<string, string> = { '5h': t('keyUsage.limit5h'), '1d': t('keyUsage.limitDaily'), '7d': t('keyUsage.limit7d') }
      const windowIcons: Record<string, 'clock' | 'calendar'> = { '5h': 'clock', '1d': 'calendar', '7d': 'calendar' }
      for (const rl of data.rate_limits) {
        const pct = rl.limit > 0 ? Math.min(Math.round((rl.used / rl.limit) * 100), 100) : 0
        items.push({
          title: windowLabels[rl.window] || rl.window,
          pct,
          amount: `${usd(rl.used)} / ${usd(rl.limit)}`,
          iconType: windowIcons[rl.window] || 'clock',
          resetAt: rl.reset_at,
        })
      }
    }
  } else {
    if (data.subscription) {
      const sub = data.subscription
      const limits = [
        { label: t('keyUsage.limitDaily'), usage: sub.daily_usage_usd, limit: sub.daily_limit_usd },
        { label: t('keyUsage.limitWeekly'), usage: sub.weekly_usage_usd, limit: sub.weekly_limit_usd },
        { label: t('keyUsage.limitMonthly'), usage: sub.monthly_usage_usd, limit: sub.monthly_limit_usd },
      ]
      for (const l of limits) {
        if (l.limit != null && l.limit > 0) {
          const pct = Math.min(Math.round((l.usage / l.limit) * 100), 100)
          items.push({ title: l.label, pct, amount: `${usd(l.usage)} / ${usd(l.limit)}`, iconType: 'calendar' })
        }
      }
    }
  }

  return items
})

const ringGridClass = computed(() => {
  const len = ringItems.value.length
  if (len === 1) return 'grid grid-cols-1 max-w-md mx-auto gap-6'
  if (len === 2) return 'grid grid-cols-1 md:grid-cols-2 gap-6'
  return 'grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6'
})

interface DetailRow {
  iconBg: string
  iconColor: string
  iconSvg: string
  label: string
  value: string
  valueClass: string
}

function getUsageColor(pct: number): string {
  if (pct > 90) return 'text-rose-500'
  if (pct > 70) return 'text-amber-500'
  return 'text-emerald-500'
}

const detailRows = computed<DetailRow[]>(() => {
  const data = resultData.value
  if (!data) return []

  const rows: DetailRow[] = []
  const ICON_CALENDAR = '<rect x="3" y="4" width="18" height="18" rx="2" ry="2"/><line x1="16" y1="2" x2="16" y2="6"/><line x1="8" y1="2" x2="8" y2="6"/><line x1="3" y1="10" x2="21" y2="10"/>'
  const ICON_DOLLAR = '<line x1="12" y1="1" x2="12" y2="23"/><path d="M17 5H9.5a3.5 3.5 0 0 0 0 7h5a3.5 3.5 0 0 1 0 7H6"/>'

  if (data.mode === 'quota_limited') {
    if (data.expires_at) {
      const daysLeft = data.days_until_expiry
      let expiryStr = formatDate(data.expires_at)
      if (daysLeft != null) {
        expiryStr += daysLeft > 0 ? ` ${t('keyUsage.daysLeft', { days: daysLeft })}` : daysLeft === 0 ? ` ${t('keyUsage.todayExpires')}` : ''
      }
      rows.push({
        iconBg: 'bg-amber-500/10', iconColor: 'text-amber-500', iconSvg: ICON_CALENDAR,
        label: t('keyUsage.expiresAt'), value: expiryStr, valueClass: '',
      })
    }
    if (data.rate_limits) {
      const windowMap: Record<string, string> = { '5h': '5H', '1d': locale.value === 'zh' ? '日' : 'D', '7d': '7D' }
      for (const rl of data.rate_limits) {
        const pct = rl.limit > 0 ? (rl.used / rl.limit) * 100 : 0
        let valueStr = `${usd(rl.used)} / ${usd(rl.limit)}`
        const resetStr = formatResetTime(rl.reset_at)
        if (resetStr) {
          valueStr += ` (⟳ ${resetStr})`
        }
        rows.push({
          iconBg: 'bg-primary-500/10', iconColor: 'text-primary-500', iconSvg: ICON_DOLLAR,
          label: `${t('keyUsage.usedQuota')} (${windowMap[rl.window] || rl.window})`,
          value: valueStr,
          valueClass: getUsageColor(pct),
        })
      }
    }
  } else {
    if (data.subscription) {
      const sub = data.subscription
      if (sub.daily_limit_usd > 0) {
        const pct = (sub.daily_usage_usd / sub.daily_limit_usd) * 100
        rows.push({
          iconBg: 'bg-primary-500/10', iconColor: 'text-primary-500', iconSvg: ICON_DOLLAR,
          label: `${t('keyUsage.usedQuota')} (${locale.value === 'zh' ? '日' : 'D'})`, value: `${usd(sub.daily_usage_usd)} / ${usd(sub.daily_limit_usd)}`, valueClass: getUsageColor(pct),
        })
      }
      if (sub.weekly_limit_usd > 0) {
        const pct = (sub.weekly_usage_usd / sub.weekly_limit_usd) * 100
        rows.push({
          iconBg: 'bg-indigo-500/10', iconColor: 'text-indigo-500', iconSvg: ICON_DOLLAR,
          label: `${t('keyUsage.usedQuota')} (${locale.value === 'zh' ? '周' : 'W'})`, value: `${usd(sub.weekly_usage_usd)} / ${usd(sub.weekly_limit_usd)}`, valueClass: getUsageColor(pct),
        })
      }
      if (sub.monthly_limit_usd > 0) {
        const pct = (sub.monthly_usage_usd / sub.monthly_limit_usd) * 100
        rows.push({
          iconBg: 'bg-emerald-500/10', iconColor: 'text-emerald-500', iconSvg: ICON_DOLLAR,
          label: `${t('keyUsage.usedQuota')} (${locale.value === 'zh' ? '月' : 'M'})`, value: `${usd(sub.monthly_usage_usd)} / ${usd(sub.monthly_limit_usd)}`, valueClass: getUsageColor(pct),
        })
      }
      if (sub.expires_at) {
        rows.push({
          iconBg: 'bg-amber-500/10', iconColor: 'text-amber-500', iconSvg: ICON_CALENDAR,
          label: t('keyUsage.subscriptionExpires'), value: formatDate(sub.expires_at), valueClass: '',
        })
      }
    }
  }

  return rows
})

// 页面不展示余额 / 剩余额度 / 订阅类型；小票只列有效期与限额用量，再补上今日请求与实时速率。
const receiptRows = computed(() => {
  const usage = resultData.value?.usage
  const rows: { label: string; value: string; valueClass: string }[] = detailRows.value.map((row) => ({
    label: row.label,
    value: row.value,
    valueClass: row.valueClass,
  }))
  if (usage) {
    rows.push({ label: t('keyUsage.todayRequests'), value: fmtNum(usage.today?.requests), valueClass: '' })
    rows.push({ label: t('keyUsage.rpmTpm'), value: `${usage.rpm || 0} / ${usage.tpm || 0}`, valueClass: '' })
  }
  return rows
})

interface MetricTile {
  label: string
  value: string
  hint: string
}

// Token 统计只保留今日数据（不含累计）。
const metricTiles = computed<MetricTile[]>(() => {
  const usage = resultData.value?.usage
  if (!usage) return []

  const today = usage.today || {}
  const avg = usage.average_duration_ms ? `${Math.round(usage.average_duration_ms)} ms` : '-'

  return [
    { label: t('keyUsage.todayRequests'), value: fmtNum(today.requests), hint: `${t('keyUsage.avgDuration')} · ${avg}` },
    { label: t('keyUsage.todayTokens'), value: fmtCompact(today.total_tokens), hint: fmtNum(today.total_tokens) },
    { label: t('keyUsage.todayInputTokens'), value: fmtCompact(today.input_tokens), hint: fmtNum(today.input_tokens) },
    { label: t('keyUsage.todayOutputTokens'), value: fmtCompact(today.output_tokens), hint: fmtNum(today.output_tokens) },
    { label: t('keyUsage.todayCacheCreation'), value: fmtCompact(today.cache_creation_tokens), hint: fmtNum(today.cache_creation_tokens) },
    { label: t('keyUsage.todayCacheRead'), value: fmtCompact(today.cache_read_tokens), hint: fmtNum(today.cache_read_tokens) },
    { label: t('keyUsage.todayCost'), value: usd(today.actual_cost), hint: t('keyUsage.dateRangeToday') },
    { label: t('keyUsage.rpmTpm'), value: `${usage.rpm || 0} / ${usage.tpm || 0}`, hint: 'RPM / TPM' },
  ]
})

// eslint-disable-next-line @typescript-eslint/no-explicit-any
const modelStats = computed<any[]>(() => resultData.value?.model_stats || [])

interface DailyUsageRow {
  date: string
  requests: number
  input_tokens: number
  output_tokens: number
  cache_read_tokens: number
  cache_write_tokens: number
  cost: number
  actual_cost?: number
}

const dailyUsageRows = computed<DailyUsageRow[]>(() => {
  const rows = resultData.value?.daily_usage
  return Array.isArray(rows) ? rows : []
})

const showDailyUsage = computed(() => Boolean(resultData.value && Array.isArray(resultData.value.daily_usage)))

// ==================== Hero card (same as RechargeHero) ====================

const queriedKey = ref('')

// ==================== Request Trace (请求溯源 tab) ====================

type TraceRange = 'all' | 'today' | '7d' | '30d'

// 输入框与 API Key tab 共用 apiKey；点「查询」后才把 Key 交给请求记录列表。
const traceKey = ref('')
const traceRange = ref<TraceRange>('all')
const traceRanges = computed(() => [
  { key: 'all' as const, label: t('keyUsage.trace.rangeAll') },
  { key: 'today' as const, label: t('keyUsage.dateRangeToday') },
  { key: '7d' as const, label: t('keyUsage.dateRange7d') },
  { key: '30d' as const, label: t('keyUsage.dateRange30d') },
])
const traceRangeIndex = computed(() => Math.max(0, traceRanges.value.findIndex((r) => r.key === traceRange.value)))
const traceDates = computed(() => {
  const timezone = getBrowserTimezone()
  if (traceRange.value === 'all') return { timezone }
  const now = new Date()
  const days = traceRange.value === 'today' ? 0 : traceRange.value === '7d' ? 7 : 30
  return {
    start: formatDateLocalInput(new Date(now.getTime() - days * 86400000)),
    end: formatDateLocalInput(now),
    timezone,
  }
})

function queryTrace() {
  const key = apiKey.value.trim()
  if (!key) {
    appStore.showInfo(t('keyUsage.enterApiKey'))
    return
  }
  traceKey.value = key
}

const maskedKey = computed(() => {
  const key = queriedKey.value || apiKey.value.trim()
  return key ? `•••• ${key.slice(-4)}` : '•••• ••••'
})

// 卡面主数值：今日费用（不展示余额 / 剩余额度）。
const heroValue = computed<number | null>(() => {
  if (!resultData.value) return null
  return Number(resultData.value.usage?.today?.actual_cost) || 0
})

const heroTarget = computed(() => Number(heroValue.value) || 0)
const heroTween = useTweenedNumber(heroTarget)
const heroAmountText = computed(() => {
  if (heroValue.value == null) return '—'
  return heroTween.value.toLocaleString('en-US', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
})

const stageRef = ref<HTMLElement | null>(null)
const tilt = reactive({ rx: 0, ry: 0, px: 50, py: 30, active: false })
let tiltFrame = 0

function onPointerMove(e: PointerEvent) {
  if (e.pointerType === 'touch') return
  const el = stageRef.value
  if (!el) return
  const rect = el.getBoundingClientRect()
  const x = (e.clientX - rect.left) / rect.width
  const y = (e.clientY - rect.top) / rect.height
  if (tiltFrame) cancelAnimationFrame(tiltFrame)
  tiltFrame = requestAnimationFrame(() => {
    tilt.ry = (x - 0.5) * 10
    tilt.rx = (0.5 - y) * 6
    tilt.px = x * 100
    tilt.py = y * 100
    tilt.active = true
  })
}

function onPointerLeave() {
  if (tiltFrame) cancelAnimationFrame(tiltFrame)
  tilt.rx = 0
  tilt.ry = 0
  tilt.px = 50
  tilt.py = 30
  tilt.active = false
}

const cardStyle = computed(() => ({
  '--rx-rx': `${tilt.rx}deg`,
  '--rx-ry': `${tilt.ry}deg`,
  '--rx-px': `${tilt.px}%`,
  '--rx-py': `${tilt.py}%`,
  '--rx-sheen': tilt.active ? '1' : '0.55',
}))

// 区块序号：接在 01-03 和环形卡之后连续编号，未出现的区块不占号。
const sectionNo = computed(() => {
  const pad = (n: number) => String(n).padStart(2, '0')
  const hasResult = showResults.value && !showLoading.value && Boolean(resultData.value)
  let n = 4 + (hasResult ? ringItems.value.length : 0)
  const stats = hasResult && metricTiles.value.length > 0 ? pad(n++) : ''
  const daily = hasResult && showDailyUsage.value ? pad(n++) : ''
  const models = hasResult && modelStats.value.length > 0 ? pad(n++) : ''
  return { stats, daily, models, api: pad(n) }
})

// ==================== API Docs ====================

const { copyToClipboard } = useClipboard()

// 优先使用后台配置的对外 API 地址，否则回落到网关地址（与本页查询同源）。
const usageEndpoint = computed(() => {
  const base = String(appStore.cachedPublicSettings?.api_base_url || '').trim().replace(/\/+$/, '').replace(/\/v1$/, '')
  return base ? `${base}/v1/usage` : buildGatewayUrl('/v1/usage')
})

const apiParams = computed(() => [
  { name: 'start_date', desc: t('keyUsage.api.paramStartDate') },
  { name: 'end_date', desc: t('keyUsage.api.paramEndDate') },
  { name: 'days', desc: t('keyUsage.api.paramDays') },
  { name: 'timezone', desc: t('keyUsage.api.paramTimezone') },
])

const apiFields = computed(() => [
  { name: 'status / isValid', desc: t('keyUsage.api.fieldStatus') },
  { name: 'usage.today / usage.total', desc: t('keyUsage.api.fieldUsage') },
  { name: 'usage.rpm / usage.tpm', desc: t('keyUsage.api.fieldRate') },
  { name: 'daily_usage[]', desc: t('keyUsage.api.fieldDaily') },
  { name: 'model_stats[]', desc: t('keyUsage.api.fieldModels') },
])

const recordsEndpoint = computed(() => usageEndpoint.value.replace(/\/v1\/usage$/, '/v1/usage/requests'))

const recordsParams = computed(() => [
  { name: 'page', desc: t('keyUsage.api.paramPage') },
  { name: 'page_size', desc: t('keyUsage.api.paramPageSize') },
  { name: 'start_date / end_date', desc: t('keyUsage.api.paramRecordsRange') },
  { name: 'timezone', desc: t('keyUsage.api.paramRecordsTimezone') },
])

const recordsFields = computed(() => [
  { name: 'items[]', desc: t('keyUsage.api.fieldRecordItems') },
  { name: 'items[].provenance', desc: t('keyUsage.api.fieldRecordProvenance') },
  { name: 'total / pages', desc: t('keyUsage.api.fieldRecordPaging') },
  { name: 'provenance.as_of', desc: t('keyUsage.api.fieldRecordAsOf') },
])

const recordsCurlExample = computed(() => {
  const query = new URLSearchParams({ page: '1', page_size: '50', timezone: getBrowserTimezone() })
  return `curl -s "${recordsEndpoint.value}?${query.toString()}" \\\n  -H "Authorization: Bearer YOUR_API_KEY"`
})

const curlExample = computed(() => {
  const end = formatDateLocalInput(new Date())
  const start = formatDateLocalInput(new Date(Date.now() - 7 * 86400000))
  const query = new URLSearchParams({ start_date: start, end_date: end, days: '30', timezone: getBrowserTimezone() })
  return `curl -s "${usageEndpoint.value}?${query.toString()}" \\\n  -H "Authorization: Bearer YOUR_API_KEY"`
})

// ==================== Utility Functions ====================

function usd(value: number | null | undefined): string {
  if (value == null || value < 0) return '-'
  return '$' + Number(value).toFixed(2)
}

function fmtNum(val: number | null | undefined): string {
  if (val == null) return '-'
  return val.toLocaleString()
}

function fmtCompact(val: number | null | undefined): string {
  if (val == null) return '-'
  if (val >= 1e9) return (val / 1e9).toFixed(2) + 'B'
  if (val >= 1e6) return (val / 1e6).toFixed(2) + 'M'
  if (val >= 1e4) return (val / 1e3).toFixed(1) + 'K'
  return val.toLocaleString()
}

function formatDate(iso: string | null | undefined): string {
  if (!iso) return '-'
  const d = new Date(iso)
  const loc = locale.value === 'zh' ? 'zh-CN' : 'en-US'
  return d.toLocaleDateString(loc, { year: 'numeric', month: 'long', day: 'numeric' })
}

function getBrowserTimezone(): string {
  try {
    return Intl.DateTimeFormat().resolvedOptions().timeZone || 'UTC'
  } catch {
    return 'UTC'
  }
}

// ==================== API Query ====================

async function fetchUsage(key: string) {
  const dateParams = getDateParams()
  const url = buildGatewayUrl('/v1/usage') + (dateParams ? '?' + dateParams : '')
  const res = await fetch(url, {
    headers: { 'Authorization': 'Bearer ' + key },
  })
  if (!res.ok) {
    const body = await res.json().catch(() => null)
    const msg = body?.error?.message || body?.message || `${t('keyUsage.queryFailed')} (${res.status})`
    throw new Error(msg)
  }
  return await res.json()
}

async function queryKey() {
  if (isQuerying.value) return
  const key = apiKey.value.trim()
  if (!key) {
    appStore.showInfo(t('keyUsage.enterApiKey'))
    return
  }

  isQuerying.value = true
  showResults.value = true
  showLoading.value = true
  resultData.value = null

  try {
    const data = await fetchUsage(key)
    resultData.value = data
    queriedKey.value = key
    showLoading.value = false
    showDatePicker.value = true

    // Trigger ring animations after DOM update
    nextTick(() => {
      triggerRingAnimation(ringItems.value)
    })

    appStore.showSuccess(t('keyUsage.querySuccess'))
  } catch (err) {
    queriedKey.value = ''
    showResults.value = false
    showLoading.value = false
    appStore.showError((err as Error).message || t('keyUsage.queryFailedRetry'))
  } finally {
    isQuerying.value = false
  }
}

// ==================== Lifecycle ====================

function initTheme() {
  const savedTheme = localStorage.getItem('theme')
  if (savedTheme === 'dark' || (!savedTheme && window.matchMedia('(prefers-color-scheme: dark)').matches)) {
    isDark.value = true
    document.documentElement.classList.add('dark')
  }
}

function formatResetTime(resetAt: string | null | undefined): string {
  if (!resetAt) return ''
  const diff = new Date(resetAt).getTime() - now.value.getTime()
  if (diff <= 0) return t('keyUsage.resetNow')
  const days = Math.floor(diff / 86400000)
  const hours = Math.floor((diff % 86400000) / 3600000)
  const mins = Math.floor((diff % 3600000) / 60000)
  if (days > 0) return `${days}d ${hours}h`
  if (hours > 0) return `${hours}h ${mins}m`
  return `${mins}m`
}

onMounted(() => {
  initTheme()
  if (!appStore.publicSettingsLoaded) {
    appStore.fetchPublicSettings()
  }
  resetTimer = setInterval(() => { now.value = new Date() }, 60000)
})

onUnmounted(() => {
  if (resetTimer) clearInterval(resetTimer)
})
</script>

<style>
/* 依赖 <html> 主题类的选择器放在非 scoped 块里：scoped 中的 :global(html.x) .y 会被编译成只剩 html.x。 */
html.editorial-ui .ku-shell { background: var(--ed-canvas); }
html.pixel-ui .ku-shell { background: var(--pixel-canvas); }
html.dark .ku-shell .ku-shell__glow {
  background-image: radial-gradient(circle at 50% 0%, rgba(255, 255, 255, 0.06), transparent 42%);
}
html.pixel-ui .ku-shell .rx-tabs,
html.pixel-ui .ku-shell .rx-tabs__pill,
html.pixel-ui .ku-shell .rx-tabs__tab {
  border-radius: var(--rx-radius-sm);
}
html.dark .ku-shell .ku-date { color-scheme: dark; }
html.dark .ku-shell .rx-cta__shine {
  background: linear-gradient(110deg, transparent 35%, rgba(255, 255, 255, 0.5) 50%, transparent 65%);
}
</style>

<style scoped>
/* ---------- 画布：与 AppLayout 的 app-shell 同源 ---------- */
.ku-shell__glow {
  z-index: 0;
  background-image: radial-gradient(circle at 50% 0%, rgba(255, 255, 255, 0.85), transparent 42%);
}

/* ---------- 顶栏 ---------- */
.ku-topbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 1.25rem 0 1.5rem;
}
.ku-brand {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-width: 0;
}
.ku-brand__logo {
  display: block;
  width: 2.5rem;
  height: 2.5rem;
  overflow: hidden;
  border-radius: var(--rx-radius-sm);
  border: 1px solid var(--rx-line);
  background: var(--rx-surface);
  box-shadow: var(--rx-highlight), var(--rx-shadow);
}
.ku-brand__logo img {
  width: 100%;
  height: 100%;
  object-fit: contain;
}
.ku-brand__name {
  font-size: 1.05rem;
  font-weight: 700;
  letter-spacing: -0.01em;
  color: var(--rx-ink);
}
.ku-icon-btn {
  display: grid;
  place-items: center;
  width: 2.4rem;
  height: 2.4rem;
  border-radius: 9999px;
  color: var(--rx-muted);
  border: 1px solid transparent;
  transition: color 0.25s ease, background 0.25s ease, border-color 0.25s ease;
}
.ku-icon-btn:hover {
  color: var(--rx-ink);
  background: var(--rx-surface);
  border-color: var(--rx-line);
}

/* ---------- 标题 ---------- */
.ku-title {
  font-family: var(--rx-display);
  font-style: var(--rx-display-style);
  font-weight: var(--rx-display-weight);
  font-size: clamp(1.6rem, 1.2rem + 1.2vw, 2.1rem);
  letter-spacing: -0.03em;
  color: var(--rx-ink);
}
.ku-subtitle {
  margin-top: 0.35rem;
  font-size: 0.9rem;
  color: var(--rx-muted);
}

/* ---------- 全息卡（与 RechargeHero 一致） ---------- */
.rx-card-stage {
  position: relative;
  width: 100%;
  perspective: 1100px;
}
.rx-card {
  position: relative;
  overflow: hidden;
  border-radius: var(--rx-radius-lg);
  color: var(--rx-card-ink);
  background: var(--rx-card-bg);
  box-shadow:
    inset 0 1px 0 rgba(255, 255, 255, 0.14),
    inset 0 0 0 1px var(--rx-card-line),
    var(--rx-shadow-lg);
  transform: rotateX(var(--rx-rx)) rotateY(var(--rx-ry));
  transform-style: preserve-3d;
  transition: transform 0.6s var(--rx-ease), box-shadow 0.6s var(--rx-ease);
}
.rx-card-stage:hover .rx-card {
  transition: transform 0.12s linear, box-shadow 0.6s var(--rx-ease);
}
.rx-card__holo {
  position: absolute;
  inset: -40%;
  background: conic-gradient(from var(--rx-angle), transparent 0deg, var(--rx-foil) 60deg, transparent 120deg, transparent 200deg, var(--rx-foil) 260deg, transparent 320deg);
  mix-blend-mode: soft-light;
  animation: ku-spin 18s linear infinite;
}
@keyframes ku-spin {
  to { --rx-angle: 360deg; }
}
.rx-card__holo::after {
  content: '';
  position: absolute;
  inset: 0;
  background: repeating-linear-gradient(115deg, rgba(255, 255, 255, 0.025) 0 1px, transparent 1px 4px);
}
.rx-card__sheen {
  position: absolute;
  inset: 0;
  background: radial-gradient(circle at var(--rx-px) var(--rx-py), rgba(255, 255, 255, 0.28), rgba(255, 255, 255, 0.04) 30%, transparent 55%);
  mix-blend-mode: soft-light;
  opacity: var(--rx-sheen);
  transition: opacity 0.4s var(--rx-ease);
}
.rx-card__body {
  position: relative;
  display: grid;
  gap: 0.85rem 1.5rem;
  padding: 1.15rem 1.35rem 1.1rem;
}
.rx-card__brand-row {
  display: flex;
  align-items: center;
  gap: 0.7rem;
}
.rx-card__chip {
  position: relative;
  display: grid;
  grid-template-rows: repeat(3, 1fr);
  gap: 2px;
  width: 2.3rem;
  height: 1.7rem;
  padding: 4px 5px;
  border-radius: 6px;
  background: linear-gradient(135deg, #efe6cf, #b9a578 55%, #e6dcc0);
  box-shadow: inset 0 0 0 1px rgba(60, 48, 20, 0.3);
}
.rx-card__chip i {
  border-top: 1px solid rgba(60, 48, 20, 0.35);
}
.rx-card__brand {
  font-size: 0.78rem;
  font-weight: 700;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  opacity: 0.8;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.rx-card__balance {
  display: flex;
  flex-direction: column;
  min-width: 0;
}
.rx-card__label {
  font-size: 0.66rem;
  font-weight: 700;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  opacity: 0.55;
}
.rx-card__amount {
  margin-top: 0.2rem;
  font-size: clamp(1.8rem, 1.2rem + 1.6vw, 2.4rem);
  font-weight: 750;
  letter-spacing: -0.035em;
  line-height: 1.05;
  font-variant-numeric: tabular-nums;
}
.rx-card__currency {
  margin-right: 0.15rem;
  font-size: 0.6em;
  font-weight: 600;
  vertical-align: 0.42em;
  opacity: 0.6;
}
.rx-card__foot {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem 1rem;
  margin-top: 0.15rem;
  padding-top: 0.75rem;
  border-top: 1px solid var(--rx-card-line);
  font-size: 0.75rem;
  letter-spacing: 0.1em;
  opacity: 0.7;
}
@media (min-width: 768px) {
  .rx-card__body {
    grid-template-columns: auto minmax(0, 1fr) auto;
    align-items: end;
    padding: 1.25rem 1.6rem 1.2rem;
  }
  .rx-card__foot {
    grid-column: 3;
    grid-row: 1 / span 2;
    align-self: center;
    margin-top: 0;
    padding-top: 0;
    border-top: 0;
    flex-direction: column;
    align-items: flex-end;
    text-align: right;
  }
}
.rx-card__holder {
  display: inline-flex;
  align-items: center;
  gap: 0.45rem;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  text-transform: uppercase;
}
.rx-card__serial {
  flex-shrink: 0;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
}
.ku-status-dot {
  width: 0.45rem;
  height: 0.45rem;
  flex-shrink: 0;
  border-radius: 9999px;
}
.ku-status-dot.is-ok { background: #34d399; box-shadow: 0 0 0 3px rgba(52, 211, 153, 0.25); }
.ku-status-dot.is-bad { background: #fb7185; box-shadow: 0 0 0 3px rgba(251, 113, 133, 0.25); }

/* ---------- 面板 / Tab / 空态（与充值页一致） ---------- */
.rx-panel { padding: 1.4rem; }
@media (min-width: 640px) {
  .rx-panel { padding: 1.75rem; }
}

.rx-tabs {
  position: relative;
  display: grid;
  grid-template-columns: repeat(var(--rx-tab-count), minmax(0, 1fr));
  width: 100%;
  max-width: 26rem;
  padding: 0.3rem;
  border-radius: 9999px;
  background: var(--rx-surface);
  border: 1px solid var(--rx-line);
  -webkit-backdrop-filter: var(--rx-blur);
  backdrop-filter: var(--rx-blur);
  box-shadow: var(--rx-highlight), var(--rx-shadow);
}
.rx-tabs__pill {
  position: absolute;
  top: 0.3rem;
  bottom: 0.3rem;
  left: 0.3rem;
  width: calc((100% - 0.6rem) / var(--rx-tab-count));
  border-radius: 9999px;
  background: var(--rx-accent);
  box-shadow: 0 1px 2px rgba(17, 17, 15, 0.14), 0 6px 18px rgba(17, 17, 15, 0.1);
  transform: translateX(calc(var(--rx-tab-index) * 100%));
  transition: transform 0.55s var(--rx-spring);
}
.rx-tabs__tab {
  position: relative;
  z-index: 1;
  padding: 0.55rem 1rem;
  border-radius: 9999px;
  font-size: 0.875rem;
  font-weight: 650;
  color: var(--rx-muted);
  transition: color 0.35s ease;
}
.rx-tabs__tab:hover { color: var(--rx-ink); }
.rx-tabs__tab.is-active {
  font-weight: 700;
  color: var(--rx-on-accent);
}
.rx-tabs__tab:focus-visible {
  outline: 2px solid var(--rx-accent);
  outline-offset: 2px;
}
.ku-head-wrap { flex-wrap: wrap; align-items: center; }
.ku-tabs-sm {
  margin-left: auto;
  width: auto;
  min-width: 12rem;
  box-shadow: var(--rx-highlight);
}
.ku-tabs-sm .rx-tabs__tab {
  padding: 0.35rem 0.8rem;
  font-size: 0.78rem;
}

.rx-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.5rem;
  padding: 3.5rem 1.5rem;
  text-align: center;
  color: var(--rx-muted);
}
.rx-empty__orb {
  width: 3rem;
  height: 3rem;
  margin-bottom: 0.75rem;
  border-radius: 9999px;
  border: 1px solid var(--rx-line-strong);
  background: radial-gradient(circle at 32% 30%, var(--rx-surface-hover), var(--rx-surface-2) 60%);
  box-shadow: var(--rx-shadow);
  animation: ku-orb 6s ease-in-out infinite;
}
@keyframes ku-orb {
  0%, 100% { transform: translateY(0); }
  50% { transform: translateY(-5px); }
}

/* ---------- Key 输入框（与充值页自定义金额输入同款） ---------- */
.ku-field {
  position: relative;
  display: flex;
  align-items: center;
  gap: 0.75rem;
  padding: 0.9rem 1rem 0.85rem 1.1rem;
  border-radius: var(--rx-radius-md);
  background: var(--rx-surface-2);
  border: 1px solid var(--rx-line);
  transition: border-color 0.3s ease, box-shadow 0.3s ease, background 0.3s ease;
}
.ku-field:focus-within {
  background: var(--rx-surface-hover);
  border-color: var(--rx-line-strong);
  box-shadow: 0 0 0 4px var(--rx-accent-soft);
}
.ku-field__icon,
.ku-field__toggle {
  display: grid;
  place-items: center;
  flex-shrink: 0;
  color: var(--rx-faint);
  transition: color 0.3s ease;
}
.ku-field__icon svg,
.ku-field__toggle svg {
  width: 1.15rem;
  height: 1.15rem;
}
.ku-field:focus-within .ku-field__icon,
.ku-field.is-filled .ku-field__icon,
.ku-field__toggle:hover {
  color: var(--rx-ink);
}
.ku-field__input {
  width: 100%;
  min-width: 0;
  border: 0;
  padding: 0;
  background: transparent;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 1rem;
  font-weight: 600;
  color: var(--rx-ink);
  outline: none;
  box-shadow: none;
}
.ku-field__input:focus {
  outline: none;
  box-shadow: none;
}
.ku-field__input::placeholder {
  font-weight: 500;
  color: var(--rx-faint);
  opacity: 0.8;
}
.ku-field__line {
  pointer-events: none;
  position: absolute;
  left: 1.1rem;
  right: 1.1rem;
  bottom: 0.4rem;
  height: 1.5px;
  border-radius: 9999px;
  background: var(--rx-accent);
  transform: scaleX(0);
  transform-origin: left;
  transition: transform 0.6s var(--rx-ease);
}
.ku-field:focus-within .ku-field__line { transform: scaleX(1); }
.ku-privacy {
  margin-top: 0.85rem;
  font-size: 0.75rem;
  color: var(--rx-faint);
}

/* ---------- 自定义日期 ---------- */
.ku-custom-range {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.6rem;
  margin-top: 1rem;
}
.ku-custom-range__sep { color: var(--rx-faint); }
.ku-date {
  padding: 0.5rem 0.75rem;
  border-radius: var(--rx-radius-sm);
  font-size: 0.82rem;
  color: var(--rx-ink);
  background: var(--rx-surface-2);
  border: 1px solid var(--rx-line);
  outline: none;
}
.ku-date:focus {
  border-color: var(--rx-line-strong);
  box-shadow: 0 0 0 3px var(--rx-accent-soft);
}
.ku-apply {
  padding: 0.5rem 1rem;
  border-radius: 9999px;
  font-size: 0.82rem;
  font-weight: 700;
  color: var(--rx-on-accent);
  background: var(--rx-accent);
  transition: transform 0.35s var(--rx-spring);
}
.ku-apply:hover { transform: translateY(-1px); }

/* ---------- 页面级 tab ---------- */
.ku-page-tabs {
  max-width: 36rem;
}

/* ---------- 请求溯源：Key 输入行 ---------- */
.ku-trace-form {
  display: flex;
  flex-wrap: wrap;
  align-items: stretch;
  gap: 0.75rem;
}
.ku-trace-form__field { flex: 1 1 20rem; }
.rx-cta.ku-trace-form__cta {
  flex: 0 0 auto;
  width: auto;
  min-width: 9rem;
  height: auto;
  min-height: 3.3rem;
  padding: 0 1.6rem;
}
@media (max-width: 639px) {
  .rx-cta.ku-trace-form__cta { width: 100%; }
}
.ku-trace-range {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.75rem;
  margin-top: 1rem;
}
.ku-trace-range__label {
  font-size: 0.7rem;
  font-weight: 800;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--rx-faint);
}
.ku-page-tabs .rx-tabs__tab {
  white-space: nowrap;
}

/* ---------- 左右两栏等高 ---------- */
.ku-col {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
@media (min-width: 1024px) {
  .ku-col__fill { flex: 1 1 0; }
}
/* 小票内容不足时，分隔线与查询按钮贴底，和左栏底边对齐 */
.ku-receipt__bottom { margin-top: auto; }

/* ---------- 详细信息小票（与充值页一致） ---------- */
.rx-receipt {
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  padding: 1.4rem;
}
.rx-receipt__head {
  display: flex;
  align-items: center;
  gap: 0.85rem;
}
.rx-receipt__eyebrow {
  font-size: 0.66rem;
  font-weight: 800;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  color: var(--rx-faint);
}
.rx-receipt__account {
  overflow: hidden;
  margin-top: 0.1rem;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.95rem;
  font-weight: 700;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: var(--rx-ink);
}
.rx-receipt__rows {
  display: flex;
  flex-direction: column;
  gap: 0.6rem;
  font-size: 0.85rem;
}
.rx-receipt__perf {
  height: 1px;
  margin: 0 -0.25rem;
  background-image: linear-gradient(90deg, var(--rx-line-strong) 50%, transparent 50%);
  background-size: 8px 1px;
  -webkit-mask-image: linear-gradient(90deg, transparent, #000 10%, #000 90%, transparent);
  mask-image: linear-gradient(90deg, transparent, #000 10%, #000 90%, transparent);
}
.ku-receipt-empty {
  font-size: 0.8rem;
  line-height: 1.55;
  color: var(--rx-faint);
}
.rx-row {
  display: flex;
  align-items: baseline;
  justify-content: space-between;
  gap: 0.75rem;
  color: var(--rx-muted);
  font-variant-numeric: tabular-nums;
}
.rx-row__strong {
  font-weight: 650;
  color: var(--rx-ink);
  text-align: right;
}

/* ---------- 主按钮（与充值页「创建订单」同款） ---------- */
.rx-cta {
  position: relative;
  display: flex;
  width: 100%;
  height: 3.3rem;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  border-radius: var(--rx-radius-md);
  font-size: 0.96rem;
  font-weight: 700;
  color: var(--rx-on-accent);
  background: var(--rx-accent);
  box-shadow: 0 1px 2px rgba(17, 17, 15, 0.14), 0 10px 24px -10px rgba(17, 17, 15, 0.35);
  transition: transform 0.4s var(--rx-spring), box-shadow 0.4s ease, opacity 0.3s ease;
}
.rx-cta:not(:disabled):hover {
  transform: translateY(-2px);
  box-shadow: 0 2px 4px rgba(17, 17, 15, 0.14), 0 16px 32px -12px rgba(17, 17, 15, 0.45);
}
.rx-cta:not(:disabled):active { transform: scale(0.98); }
.rx-cta:focus-visible {
  outline: 2px solid var(--rx-accent);
  outline-offset: 3px;
}
.rx-cta:disabled {
  cursor: not-allowed;
  opacity: 0.5;
  box-shadow: none;
}
.rx-cta__content {
  position: relative;
  display: inline-flex;
  align-items: center;
  gap: 0.55rem;
}
.rx-cta__arrow {
  width: 1.05rem;
  height: 1.05rem;
  transition: transform 0.4s var(--rx-spring);
}
.rx-cta:not(:disabled):hover .rx-cta__arrow { transform: translateX(4px); }
.rx-cta__shine {
  pointer-events: none;
  position: absolute;
  inset: 0;
  background: linear-gradient(110deg, transparent 35%, rgba(255, 255, 255, 0.22) 50%, transparent 65%);
  transform: translateX(-120%);
}
.rx-cta:not(:disabled) .rx-cta__shine {
  animation: ku-sweep 4.5s ease-in-out infinite 1.2s;
}
@keyframes ku-sweep {
  0%, 65% { transform: translateX(-120%); }
  100% { transform: translateX(120%); }
}
.rx-cta__spinner {
  width: 1rem;
  height: 1rem;
  border-radius: 9999px;
  border: 2px solid currentColor;
  border-right-color: transparent;
  animation: ku-rotate 0.8s linear infinite;
}
@keyframes ku-rotate {
  to { transform: rotate(360deg); }
}

/* ---------- 骨架 ---------- */
.rx-skeleton {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}
.rx-skeleton__panel {
  position: relative;
  display: block;
  overflow: hidden;
  border-radius: var(--rx-radius-lg);
  background: var(--rx-surface-2);
  border: 1px solid var(--rx-line-soft);
}
.rx-skeleton__panel::after {
  content: '';
  position: absolute;
  inset: 0;
  background: linear-gradient(100deg, transparent 20%, var(--rx-surface-hover) 50%, transparent 80%);
  opacity: 0.7;
  transform: translateX(-100%);
  animation: ku-shimmer 1.6s ease-in-out infinite;
}
@keyframes ku-shimmer {
  to { transform: translateX(100%); }
}

/* ---------- 环形额度卡 ---------- */
.ku-ring-track { stroke: var(--rx-line); }
.progress-ring {
  transition: stroke-dashoffset 1.2s cubic-bezier(0.4, 0, 0.2, 1);
  transform: rotate(-90deg);
  transform-origin: 50% 50%;
}
.ku-ring__big {
  font-size: 1.85rem;
  font-weight: 800;
  letter-spacing: -0.04em;
  font-variant-numeric: tabular-nums;
  color: var(--rx-ink);
}
.ku-ring__label {
  margin-top: 0.1rem;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--rx-faint);
}
.ku-ring__amount {
  margin-top: 0.3rem;
  font-size: 0.8rem;
  font-weight: 650;
  font-variant-numeric: tabular-nums;
  color: var(--rx-ink-2);
}

/* ---------- Token 统计：rx-metric 指标片 ---------- */
.ku-section-head--bare {
  margin-bottom: 0;
  padding: 0 0.25rem;
}
.ku-metric {
  transition: border-color 0.3s ease, transform 0.35s var(--rx-ease);
}
.ku-metric:hover {
  border-color: var(--rx-line-strong);
  transform: translateY(-2px);
}
.ku-metric .rx-metric__value {
  font-size: 1.55rem;
}

/* ---------- 行卡片（同订单页 rx-order） ---------- */
.ku-rows__caption {
  display: flex;
  justify-content: space-between;
  padding: 0 1rem 0.5rem;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--rx-faint);
}
.ku-rows {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
}
.ku-row {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  align-items: center;
  gap: 1rem;
  padding: 0.85rem 1rem;
  border-radius: var(--rx-radius-md);
  background: var(--rx-surface-2);
  border: 1px solid var(--rx-line-soft);
  transition: border-color 0.25s ease, background 0.25s ease, transform 0.35s var(--rx-ease);
  animation: ku-row-in 0.5s var(--rx-ease) both;
  animation-delay: calc(min(var(--rx-i, 0), 12) * 35ms);
}
.ku-row:hover {
  background: var(--rx-surface-hover);
  border-color: var(--rx-line-strong);
  transform: translateX(2px);
}
@keyframes ku-row-in {
  from { opacity: 0; transform: translateY(6px); }
  to { opacity: 1; transform: none; }
}
.ku-row__main { min-width: 0; }
.ku-row__title {
  font-family: var(--rx-display);
  font-style: var(--rx-display-style);
  font-size: 1rem;
  font-weight: 600;
  color: var(--rx-ink);
  font-variant-numeric: tabular-nums;
}
.ku-row__title--mono {
  overflow: hidden;
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-style: normal;
  font-size: 0.9rem;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.ku-row__meta {
  display: flex;
  flex-wrap: wrap;
  gap: 0.25rem 0.9rem;
  margin-top: 0.3rem;
  font-size: 0.75rem;
  color: var(--rx-faint);
  font-variant-numeric: tabular-nums;
}
.ku-row__meta b {
  font-weight: 650;
  color: var(--rx-ink-2);
}
.ku-row__amount {
  font-size: 1.1rem;
  font-weight: 800;
  letter-spacing: -0.03em;
  color: var(--rx-ink);
  font-variant-numeric: tabular-nums;
}

/* ---------- API 接口说明 ---------- */
.ku-api__divider {
  height: 1px;
  margin: 2rem 0 1.5rem;
  background: var(--rx-line);
}
.ku-api__subtitle {
  margin-bottom: 0.8rem;
  font-size: 1rem;
  font-weight: 700;
  color: var(--rx-ink);
}
.ku-api__desc {
  margin-top: -0.4rem;
  font-size: 0.85rem;
  line-height: 1.6;
  color: var(--rx-muted);
}
.ku-api__grid {
  display: grid;
  gap: 0 1.25rem;
}
@media (min-width: 900px) {
  .ku-api__grid { grid-template-columns: minmax(0, 1.4fr) minmax(0, 1fr); }
}
.ku-api__block { margin-top: 1.25rem; }
.ku-api__label {
  margin-bottom: 0.6rem;
  font-size: 0.68rem;
  font-weight: 800;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--rx-faint);
}
.ku-api__note {
  margin-top: 0.5rem;
  font-size: 0.75rem;
  color: var(--rx-faint);
}
.ku-code {
  position: relative;
  border-radius: var(--rx-radius-md);
  background: var(--rx-surface-2);
  border: 1px solid var(--rx-line);
}
.ku-code pre {
  overflow-x: auto;
  margin: 0;
  padding: 1rem 5rem 1rem 1.1rem;
}
.ku-code code {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.8rem;
  line-height: 1.65;
  color: var(--rx-ink);
  white-space: pre;
}
.ku-code--inline {
  display: flex;
  align-items: center;
  gap: 0.75rem;
  min-height: 2.9rem;
  padding: 0.6rem 0.6rem 0.6rem 1.1rem;
}
.ku-code--inline code {
  flex: 1;
  min-width: 0;
  overflow-x: auto;
}
.ku-code__verb {
  margin-right: 0.35rem;
  padding: 0.1rem 0.4rem;
  border-radius: 6px;
  font-size: 0.7rem;
  font-weight: 800;
  color: var(--rx-on-accent);
  background: var(--rx-accent);
}
.ku-code__copy {
  flex-shrink: 0;
  padding: 0.35rem 0.8rem;
  border-radius: 9999px;
  font-size: 0.75rem;
  font-weight: 700;
  color: var(--rx-ink-2);
  background: var(--rx-surface);
  border: 1px solid var(--rx-line);
  transition: color 0.2s ease, border-color 0.2s ease;
}
.ku-code__copy:hover {
  color: var(--rx-ink);
  border-color: var(--rx-line-strong);
}
.ku-code > .ku-code__copy {
  position: absolute;
  top: 0.6rem;
  right: 0.6rem;
}
.ku-code--inline > .ku-code__copy { position: static; }
.ku-rows--compact { gap: 0.4rem; }
.ku-row--param {
  grid-template-columns: minmax(9rem, auto) minmax(0, 1fr);
  padding: 0.65rem 1rem;
  animation: none;
}
.ku-row--param:hover { transform: none; }
.ku-param__name {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 0.8rem;
  font-weight: 700;
  color: var(--rx-ink);
}
.ku-param__desc {
  font-size: 0.8rem;
  line-height: 1.55;
  color: var(--rx-muted);
}
@media (max-width: 639px) {
  .ku-row--param { grid-template-columns: 1fr; gap: 0.25rem; }
}

@media (prefers-reduced-motion: reduce) {
  .ku-row { animation: none; }
  .rx-card__holo { animation: none; }
}
</style>
