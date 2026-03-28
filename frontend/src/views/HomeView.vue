<template>
  <div class="home-page">
    <HomeSidebar />
    <main class="home-content">
      <Header />

      <section class="topic-strip">
        <button
          v-for="topic in topics"
          :key="topic"
          type="button"
          :class="['topic-strip__item', { 'is-active': topic === activeTopic }]"
          @click="handleTopicChange(topic)"
        >
          {{ topic }}
        </button>
      </section>

      <section class="hero-grid">
        <article class="hero-card hero-card--warm">
          <p class="hero-card__tag">今日推荐</p>
          <h1>像内容社区一样展示你的文章，而不是传统博客列表。</h1>
          <p>当前保留原有文章接口，只重做首页视觉和排版结构。</p>
        </article>

        <article class="hero-card hero-card--light">
          <p class="hero-card__tag">数据状态</p>
          <h2>真实文章优先显示</h2>
          <p>接口正常时渲染后台文章，数据不足时用静态卡片补齐视觉密度。</p>
        </article>

        <article class="hero-card hero-card--accent">
          <p class="hero-card__tag">快捷入口</p>
          <div class="hero-actions">
            <a href="#/login">登录</a>
            <a href="#/register">注册</a>
            <a href="#/about">关于站点</a>
          </div>
        </article>
      </section>

      <ArticleList :active-topic="activeTopic" />
    </main>
  </div>
</template>

<script>
import ArticleList from '@/components/ArticleList.vue';
import Header from '@/components/Header.vue';
import HomeSidebar from '@/components/HomeSidebar.vue';

export default {
  name: 'HomeView',
  components: {
    ArticleList,
    Header,
    HomeSidebar
  },
  data() {
    return {
      topics: ['推荐', '穿搭', '美食', '彩妆', '影视', '职场', '情感', '家居', '游戏', '旅行', '健身']
    };
  },
  computed: {
    activeTopic() {
      const topic = this.$route.query.topic;
      return typeof topic === 'string' && this.topics.includes(topic) ? topic : '推荐';
    }
  },
  methods: {
    handleTopicChange(topic) {
      const search = this.$route.query.search;
      const query = {};

      if (typeof search === 'string' && search.trim()) {
        query.search = search.trim();
      }

      if (topic !== '推荐') {
        query.topic = topic;
      }

      this.$router.push({
        path: '/',
        query
      }).catch(error => {
        if (error?.name !== 'NavigationDuplicated') {
          console.error('Error navigating to topic results:', error);
        }
      });
    }
  }
}
</script>

<style scoped lang="scss">
@import '@/styles/views/home.scss';
</style>