<template>
    <section class="feed-section">
        <div class="feed-section__head">
            <div>
                <p class="feed-section__eyebrow">{{ activeTopic }}</p>
                <h2>为你精选的灵感卡片</h2>
            </div>
            <p class="feed-section__desc">保留原有接口数据，未接好的内容先用静态卡片填充外观。</p>
        </div>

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
    </section>
</template>

<script>

export default {
    name: 'ArticleList',
    props: {
        activeTopic: {
            type: String,
            default: '推荐'
        }
    },
    data() {
        return {
            articles: []
        };
    },
    watch: {
        '$route.query': {
            deep: true,
            immediate: true,
            handler() {
                this.fetchArticles();
            }
        }
    },
    computed: {
        normalizedArticles() {
            return this.articles.map((article, index) => ({
                cardKey: `article-${article.id || article.ID || index}`,
                title: article.title || '未命名文章',
                excerpt: article.content || '这篇文章暂时没有摘要。',
                author: article.user?.username || 'Unknown',
                authorInitial: (article.user?.username || 'U').slice(0, 1).toUpperCase(),
                likes: article.likes,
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
    methods: {
        fetchArticles() {
            const keyword = typeof this.$route.query.search === 'string' ? this.$route.query.search.trim() : '';
            const topic = typeof this.$route.query.topic === 'string' ? this.$route.query.topic.trim() : '';
            const category = topic && topic !== '推荐' ? topic : '';
            const authToken = localStorage.getItem('auth_token');
            const headers = {
                'Content-Type': 'application/json'
            };

            if (authToken) {
                headers.Authorization = authToken;
            }

            if (keyword || category) {
                const searchParams = new URLSearchParams();

                if (keyword) {
                    searchParams.set('search', keyword);
                }

                if (category) {
                    searchParams.set('category', category);
                }

                fetch(`/api/article/filter/?${searchParams.toString()}`, { headers })
                    .then(response => response.json())
                    .then(data => {
                        this.articles = Array.isArray(data) ? data : [];
                    })
                    .catch(error => {
                        console.error('Error fetching search results:', error);
                        this.articles = [];
                    });
                return;
            }

            fetch('/api/article/articles', { headers })
                .then(response => response.json())
                .then(data => {
                    this.articles = Array.isArray(data) ? data : [];
                })
                .catch(error => {
                    console.error('Error fetching articles:', error);
                    this.articles = [];
                });
        }
    }
}
</script>

<style scoped lang="scss">
@import '@/styles/components/article-list.scss';
@import '@/styles/shared/masonry.scss';
</style>