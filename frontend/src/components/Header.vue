<template>
    <header class="topbar">
        <div class="topbar__search">
            <span class="topbar__search-icon">⌕</span>
            <input type="text" placeholder="搜索文章、作者、灵感" v-model="searchQuery" @keyup.enter="performSearch">
        </div>
        <nav class="topbar__nav">
            <router-link to="/about">创作中心</router-link>
            <a href="#/about">业务合作</a>
            <a v-if="username" :href="`#/user/${user_id}`" class="topbar__avatar-link">
                <img :src="portrait" alt="头像" class="topbar__avatar">
                <span>{{ username }}</span>
            </a>
            <a v-else href="#/login" class="topbar__cta">登录</a>
        </nav>
    </header>
</template>

<script>
export default {
    name: 'Header',
    data() {
        return {
            user_id: '', // 这里可以定义用户ID
            username: '', // 这里可以定义一些数据属性
            portrait: '', // 这里可以定义头像URL
            searchQuery: ''
        }
    },
    watch: {
        '$route.query.search': {
            immediate: true,
            handler(search) {
                this.searchQuery = typeof search === 'string' ? search : '';
            }
        }
    },
    computed: {
        avatarText() {
            return this.username ? this.username.slice(0, 1).toUpperCase() : 'W';
        }
    },
    mounted() {
        // 纯 JWT 方案：从 localStorage 读取 token 并解析 payload。
        // 这里仅用于前端展示用户信息，不在前端做签名验真；服务端接口仍会严格验签。
        const payload = this.getPayloadFromToken(localStorage.getItem('auth_token'));
        this.user_id = payload.user_id || '';
        this.username = payload.username || '';
        this.portrait = payload.portrait || '';
        console.log('Mounted Header, user_id:', this.user_id, 'username:', this.username, 'portrait:', this.portrait);
    },
    methods: {
        getPayloadFromToken(authToken) {
            if (!authToken) {
                return {};
            }
            try {
                // authToken 格式为 "Bearer <jwt>"，取空格后的 jwt 部分。
                const jwtToken = authToken.split(' ')[1] || authToken;
                const payloadPart = jwtToken.split('.')[1];
                if (!payloadPart) {
                    return {};
                }

                // JWT 使用 base64url 编码，这里先转回标准 base64 再解码 JSON。
                const normalized = payloadPart.replace(/-/g, '+').replace(/_/g, '/');
                const decoded = decodeURIComponent(escape(window.atob(normalized)));
                return JSON.parse(decoded);
            } catch (error) {
                console.error('Error parsing jwt payload:', error);
                return {};
            }
        },
        performSearch() {
            const keyword = this.searchQuery.trim();
            const topic = this.$route.query.topic;
            const query = {};

            if (keyword) {
                query.search = keyword;
            }

            if (typeof topic === 'string' && topic.trim()) {
                query.topic = topic;
            }

            this.$router.push({
                path: '/',
                query
            }).catch(error => {
                if (error?.name !== 'NavigationDuplicated') {
                    console.error('Error navigating to search results:', error);
                }
            });
        }
    }
}

</script>

<style scoped lang="scss">
@import '@/styles/components/header.scss';
</style>