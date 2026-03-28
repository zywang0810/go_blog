<template>
  <aside class="home-sidebar">
        <div class="brand-mark">
        <a href="#/" ><img src="@/assets/logo.png" alt="WeBlog logo" class="brand-mark__logo"></a>
            <div>
                <p class="brand-mark__title">WeBlog</p>
                <p class="brand-mark__subtitle">发现真实博客生活</p>
            </div>
        </div>
    

    <nav class="sidebar-nav">
      <a
        v-for="item in navigationItems"
        :key="item.label"
        :href="item.href"
        :class="['sidebar-nav__item', { 'is-active': item.active }]"
      >
        <span class="sidebar-nav__icon">{{ item.icon }}</span>
        <span>{{ item.label }}</span>
      </a>
    </nav>

    <div class="sidebar-card">
      <p class="sidebar-card__eyebrow">今日灵感</p>
      <h2>把博客首页做成你自己的内容广场。</h2>
      <p>先展示内容氛围，复杂功能后续再接接口。</p>
      <a href="#/register" class="sidebar-card__action">去完善账号</a>
    </div>
  </aside>
</template>

<script>
export default {
    name: 'HomeSidebar',
    data() {
        return {
            user_id: '', // 这里可以定义用户ID
        }
    },
    computed: {
    navigationItems() {
        const currentPath = this.$route.path || '/';

        return [
            { label: '发现', icon: '⌂', href: '#/', active: currentPath === '/' },
            { label: '直播', icon: '▶', href: '#/create', active: currentPath === '/create' },
            { label: '发布', icon: '+', href: '#/create', active: currentPath === '/create' },
            { label: '通知', icon: '○', href: '#/login', active: currentPath === '/login' },
            { label: '我', icon: '●', href: `#/user/${this.user_id}`, active: currentPath === '/login' }
            ];
        }
    },
    mounted(){
        this.user_id = this.getUserIDFromToken();
    },
    methods:{
        getUserIDFromToken(){
            const authToken = localStorage.getItem('auth_token');
            if (!authToken) {
                    return '';
                }
            try {
                // authToken 格式为 "Bearer <jwt>"，取空格后的 jwt 部分。
                const jwtToken = authToken.split(' ')[1] || authToken;
                const payloadPart = jwtToken.split('.')[1];
                if (!payloadPart) {
                    return '';
                }

                // JWT 的 payload 是 base64url JSON，解码后读取 user_id。
                const normalized = payloadPart.replace(/-/g, '+').replace(/_/g, '/');
                const decoded = decodeURIComponent(escape(window.atob(normalized)));
                const payload = JSON.parse(decoded);
                return payload.user_id || '';
            } catch (error) {
                console.error('Error parsing jwt payload:', error);
                return '';
            }
        }
    }

};
</script>

<style scoped lang="scss">
@import '@/styles/components/home-sidebar.scss';
</style>