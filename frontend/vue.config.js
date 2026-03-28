const { defineConfig } = require('@vue/cli-service')
module.exports = defineConfig({
  transpileDependencies: true
})
// 解决跨域问题
module.exports = {
  devServer: {
    proxy: {
      '/api': {
        target: 'http://localhost:80', // 后端服务器地址
        changeOrigin: true, // 是否改变请求头中的origin字段
        pathRewrite: { '^/api': '' }, // 重写路径，将/api替换为空
      },
    },
  },
}