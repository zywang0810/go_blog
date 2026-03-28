<template>
    <div class="home-page">
        <!-- 左侧固定导航区：复用首页侧边栏组件 -->
        <HomeSidebar />

        <!-- 右侧主内容区：顶部导航 + 用户信息卡片 + 文章列表 -->
        <main class="home-content">
            <Header />

            <!-- 用户信息卡片：头像、用户名展示/编辑入口 -->
            <div class="user-detail">
                <!--
                    头像上传区的交互规则：
                    1. 只有当前登录用户查看自己的主页时，头像才可点击。
                    2. 点击头像后，实际触发隐藏的 file input，让用户从本地选图片。
                    3. 选完图片后，前端把文件和 user_id 一起提交给后端上传接口。
                -->
                <button
                    v-if="canEditProfile"
                    class="user-detail__avatar-button"
                    type="button"
                    :disabled="isUploadingPortrait"
                    @click="triggerPortraitPicker"
                >
                    <img :src="user?.portrait" alt="User Portrait" width="50"/>
                    <span class="user-detail__avatar-overlay">
                        {{ isUploadingPortrait ? '上传中...' : '更换头像' }}
                    </span>
                </button>
                <p v-else><img :src="user?.portrait" alt="User Portrait" width="50"/></p>

                <input
                    ref="portraitInput"
                    class="user-detail__file-input"
                    type="file"
                    accept="image/png,image/jpeg,image/gif,image/webp"
                    @change="handlePortraitSelected"
                >

                <!-- 用户名编辑区：默认展示文本，点击编辑后切换为输入框 -->
                <div class="user-detail__name-row">
                    <h1 v-if="!isEditingUsername" class="user-detail__name">{{ user?.username }}</h1>
                    <input
                        v-else
                        ref="usernameInput"
                        v-model.trim="newUsername"
                        class="user-detail__name-input"
                        type="text"
                        :placeholder="user?.username || '输入新用户名'"
                        @keydown.enter.prevent="saveUsername"
                        @keydown.esc.prevent="cancelEditingUsername"
                    />
                    <button
                        v-if="user_id === user?.id && !isEditingUsername"
                        class="user-detail__edit-button"
                        type="button"
                        aria-label="编辑用户名"
                        @click="startEditingUsername"
                    >
                        ✎
                    </button>
                </div>
                <p v-if="isEditingUsername" class="user-detail__edit-tip">按回车保存，按 Esc 取消</p>
                <p v-if="canEditProfile" class="user-detail__avatar-tip">点击头像可从本地选择新图片并上传</p>
            </div>

            <!-- 用户文章区：保持 masonry 卡片布局，放在 main 内避免被侧边栏布局打散 -->
            <div class="masonry-grid">
                <article
                    v-for="article in displayArticles"
                    :key="article.cardKey"
                    :class="['masonry-card', `masonry-card--${article.variant}`]"
                >
                    <a v-if="article.link" :href="article.link" class="masonry-card__link">
                        <div v-if="article.image" class="masonry-card__media">
                            <img :src="article.image" :alt="article.title">
                        </div>
                        <div v-else-if="article.quote" class="masonry-card__quote">“</div>
                        <div class="masonry-card__body">
                            <h3>{{ article.title }}</h3>
                            <p>{{ article.excerpt }}</p>
                        </div>
                    </a>

                    <div v-else class="masonry-card__link masonry-card__link--static">
                        <div v-if="article.image" class="masonry-card__media">
                            <img :src="article.image" :alt="article.title">
                        </div>
                        <div v-else-if="article.quote" class="masonry-card__quote">“</div>
                        <div class="masonry-card__body">
                            <h3>{{ article.title }}</h3>
                            <p>{{ article.excerpt }}</p>
                        </div>
                    </div>

                    <div class="masonry-card__meta">
                        <a v-if="article.authorLink" :href="article.authorLink" class="masonry-card__author">
                            <span class="masonry-card__avatar">{{ article.authorInitial }}</span>
                            <span>{{ article.author }}</span>
                        </a>
                        <span v-else class="masonry-card__author">
                            <span class="masonry-card__avatar">{{ article.authorInitial }}</span>
                            <span>{{ article.author }}</span>
                        </span>
                        <span class="masonry-card__likes">♡ {{ article.likes }}</span>
                    </div>
                </article>
            </div>
        </main>
    </div>
</template>

<script>
import Header from '@/components/Header.vue';
import HomeSidebar from '@/components/HomeSidebar.vue';

    export default {
        name: 'UserDetailView',
        components: {
            Header,
            HomeSidebar
        },
        data() {
            return {
                user_id: '', // 用于存储当前登录用户ID
                user: null, // 用于存储用户详情数据
                articles: [], // 用于存储用户的文章列表
                newUsername: '',
                isEditingUsername: false,
                isUploadingPortrait: false
            };
        },
        computed: {
            canEditProfile() {
                return this.user_id !== '' && this.user_id === this.user?.id;
            },
            normalizedArticles() {
            return this.articles.map((article, index) => ({
                cardKey: `article-${article.id || article.ID || index}`,
                title: article.title || '未命名文章',
                excerpt: article.content || '这篇文章暂时没有摘要。',
                author: article.user?.username || 'Unknown',
                authorInitial: (article.user?.username || 'U').slice(0, 1).toUpperCase(),
                likes: article.likes ,
                variant: article.image ? 'photo' : index % 3 === 0 ? 'warm' : index % 3 === 1 ? 'paper' : 'quote',
                quote: !article.image && index % 3 === 2,
                image: article.image || '',
                link: article.id ? `#/article/${article.id}` : '',
                authorLink: article.user?.id ? `#/user/${article.user.id}` : ''
                }));
            },
            displayArticles() {
                const articles = [...this.normalizedArticles];
                
                return [...articles];
            }
        },
        mounted() {
            this.getUserDetail(); // 组件挂载后获取用户详情
            this.user_id = this.getUserIDFromToken(); // 从 JWT 获取当前登录用户ID
        },
        methods: {
            getUserDetail() {
                const authToken = localStorage.getItem('auth_token');
                const headers = {
                    'Content-Type': 'application/json'
                };

                if (authToken) {
                    headers.Authorization = authToken;
                }
                const userId = this.$route.params.id; // 从路由参数中获取用户ID

                fetch(`/api/user/detail/${userId}`, { headers })
                    .then(response => response.json())
                    .then(data => {
                        this.user = data.user; // 将获取到的用户详情数据赋值给user
                        this.articles = data.articles; // 将获取到的文章数据赋值给articles
                        this.newUsername = data.user?.username || '';
                    })
                    .catch(error => {
                        console.error('Error fetching user detail:', error);
                    });
            },
            // 这个方法不直接操作文件，只负责把点击动作转交给隐藏的 input。
            // 这样可以保持页面样式自由，不必使用浏览器默认的文件选择按钮。
            triggerPortraitPicker() {
                if (this.isUploadingPortrait) {
                    return;
                }

                this.$refs.portraitInput?.click();
            },
            // 选中文件后的处理入口。
            // 这里先拿到用户选中的第一个文件，再交给真正的上传方法。
            async handlePortraitSelected(event) {
                const file = event.target.files?.[0];

                if (!file) {
                    return;
                }

                try {
                    await this.uploadPortrait(file);
                } finally {
                    // 同一个文件如果下次还要再选，input 的 value 必须清空；
                    // 否则浏览器可能认为“没有变化”，不会再次触发 change 事件。
                    event.target.value = '';
                }
            },
            // 头像上传的真正逻辑。
            // 这里使用 FormData，因为上传文件时浏览器会自动拼好 multipart/form-data 请求体。
            async uploadPortrait(file) {
                if (!this.canEditProfile) {
                    return;
                }

                const authToken = localStorage.getItem('auth_token');
                if (!authToken) {
                    console.error('Missing auth token for portrait upload');
                    return;
                }

                const formData = new FormData();
                formData.append('user_id', this.user_id);
                formData.append('portrait', file);

                this.isUploadingPortrait = true;

                try {
                    const response = await fetch('/api/user/portrait/upload', {
                        method: 'POST',
                        headers: {
                            Authorization: authToken
                        },
                        body: formData
                    });

                    // 后端理想情况下会返回 JSON，但如果服务端报错时返回了纯文本，
                    // 这里也尽量把错误读出来，避免前端只看到一个 JSON 解析异常。
                    const rawText = await response.text();
                    let data = {};

                    try {
                        data = rawText ? JSON.parse(rawText) : {};
                    } catch (parseError) {
                        data = { error: rawText || parseError.message };
                    }

                    if (!response.ok || data.success !== 'true') {
                        throw new Error(data.error || data.message || 'Portrait upload failed');
                    }

                    // 上传成功后只更新头像字段，不刷新整页。
                    // 这样不会影响用户名编辑、文章列表等现有功能。
                    this.user = {
                        ...this.user,
                        portrait: data.portrait
                    };
                } catch (error) {
                    console.error('Error uploading portrait:', error);
                } finally {
                    this.isUploadingPortrait = false;
                }
            },
            // 进入编辑态后，输入框回填旧用户名并自动聚焦。
            startEditingUsername() {
                this.newUsername = this.user?.username || '';
                this.isEditingUsername = true;
                this.$nextTick(() => {
                    this.$refs.usernameInput?.focus();
                    this.$refs.usernameInput?.select();
                });
            },
            cancelEditingUsername() {
                this.isEditingUsername = false;
                this.newUsername = this.user?.username || '';
            },
            // 回车保存时，只有输入了新值才真正发请求。
            saveUsername() {
                const nextUsername = this.newUsername.trim();

                if (!nextUsername || nextUsername === this.user?.username) {
                    this.cancelEditingUsername();
                    return;
                }

                this.changeUsername(nextUsername);
            },
            getUserIDFromToken() {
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
            },
            deleteArticle(id){
                fetch('/api/article/delete',{
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({ id })
                })
                .then(response => response.json())
                .then(data => {
                    if (data.success === "true") {
                        // 删除成功，刷新页面以更新文章列表
                        window.location.reload();
                    } else {
                        console.error('Error deleting article:', data.message);
                    }
                })
                .catch(error => {
                    console.error('Error deleting article:', error);
                });
            },
            // 保存成功后同步更新本地 token 和页面上的用户名，避免整页刷新。
            changeUsername(nextUsername) {
                fetch('/api/user/update', {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify({ id: this.user_id, 
                                        portrait: this.user.portrait, 
                                        username: nextUsername,
                                        password: this.user.password})
                })
                .then(response => response.json())
                .then(data => {
                    if (data.success === "true") {
                        // 更新 localStorage 中的 token 以反映新的用户名（如果 token 中包含用户名信息）
                        if (data.token) {
                            localStorage.setItem('auth_token', data.token);
                        }
                        this.user = {
                            ...this.user,
                            username: nextUsername
                        };
                        this.newUsername = nextUsername;
                        this.isEditingUsername = false;
                    } else {
                        console.error('Error changing username:', data.message);
                    }
                })
                .catch(error => {
                    console.error('Error changing username:', error);
                });
            }
        }
    }
</script>

<style scoped lang="scss">
@import '@/styles/views/user-detail.scss';
@import '@/styles/shared/masonry.scss';
</style>