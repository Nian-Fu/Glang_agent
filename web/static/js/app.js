const API_BASE = '/api/v1';

const { createApp } = Vue;

createApp({
    data() {
        return {
            currentPage: 'home',
            isLoggedIn: false,
            token: localStorage.getItem('token') || '',
            username: '',
            userEmail: '',
            cartCount: 0,
            products: [],
            cartItems: [],
            orders: [],
            currentProduct: null,
            quantity: 1,
            searchKeyword: '',
            loginForm: {
                email: '',
                password: ''
            },
            registerForm: {
                username: '',
                email: '',
                password: '',
                phone: ''
            }
        }
    },
    computed: {
        cartTotal() {
            return this.cartItems.reduce((total, item) => {
                return total + (item.product.price * item.quantity);
            }, 0);
        }
    },
    mounted() {
        if (this.token) {
            this.checkAuth();
            this.loadCart();
            this.loadOrders();
        }
        this.loadProducts();
    },
    methods: {
        showPage(page) {
            this.currentPage = page;
            if (page === 'products') {
                this.loadProducts();
            } else if (page === 'cart') {
                this.loadCart();
            } else if (page === 'orders') {
                this.loadOrders();
            }
        },
        async checkAuth() {
            try {
                const response = await fetch(`${API_BASE}/profile`, {
                    headers: {
                        'Authorization': `Bearer ${this.token}`
                    }
                });
                if (response.ok) {
                    const data = await response.json();
                    this.isLoggedIn = true;
                    this.username = data.username;
                    this.userEmail = data.email;
                } else {
                    this.logout();
                }
            } catch (error) {
                console.error('Auth check failed:', error);
                this.logout();
            }
        },
        async login() {
            try {
                const response = await fetch(`${API_BASE}/login`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify(this.loginForm)
                });
                const data = await response.json();
                if (response.ok) {
                    this.token = data.token;
                    localStorage.setItem('token', this.token);
                    this.isLoggedIn = true;
                    this.username = data.user.username;
                    this.userEmail = data.user.email;
                    this.showPage('home');
                    this.loadCart();
                    alert('登录成功！');
                } else {
                    alert('登录失败: ' + data.error);
                }
            } catch (error) {
                console.error('Login error:', error);
                alert('登录失败，请重试');
            }
        },
        async register() {
            try {
                const response = await fetch(`${API_BASE}/register`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json'
                    },
                    body: JSON.stringify(this.registerForm)
                });
                const data = await response.json();
                if (response.ok) {
                    this.token = data.token;
                    localStorage.setItem('token', this.token);
                    this.isLoggedIn = true;
                    this.username = data.user.username;
                    this.userEmail = data.user.email;
                    this.showPage('home');
                    alert('注册成功！');
                } else {
                    alert('注册失败: ' + data.error);
                }
            } catch (error) {
                console.error('Register error:', error);
                alert('注册失败，请重试');
            }
        },
        logout() {
            this.token = '';
            this.isLoggedIn = false;
            this.username = '';
            this.userEmail = '';
            this.cartItems = [];
            this.cartCount = 0;
            localStorage.removeItem('token');
            this.showPage('home');
        },
        async loadProducts() {
            try {
                const response = await fetch(`${API_BASE}/products`);
                const data = await response.json();
                if (response.ok) {
                    this.products = data.products || [];
                }
            } catch (error) {
                console.error('Load products error:', error);
            }
        },
        async searchProducts() {
            try {
                const url = `${API_BASE}/products/search?keyword=${encodeURIComponent(this.searchKeyword)}`;
                const response = await fetch(url);
                const data = await response.json();
                if (response.ok) {
                    this.products = data.products || [];
                }
            } catch (error) {
                console.error('Search error:', error);
            }
        },
        async viewProduct(productId) {
            try {
                const response = await fetch(`${API_BASE}/products/${productId}`);
                const data = await response.json();
                if (response.ok) {
                    this.currentProduct = data.product;
                    this.currentPage = 'product-detail';
                    this.quantity = 1;
                }
            } catch (error) {
                console.error('View product error:', error);
            }
        },
        async addToCart(productId) {
            if (!this.isLoggedIn) {
                alert('请先登录');
                this.showPage('login');
                return;
            }
            try {
                const response = await fetch(`${API_BASE}/cart`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${this.token}`
                    },
                    body: JSON.stringify({
                        product_id: productId,
                        quantity: 1
                    })
                });
                const data = await response.json();
                if (response.ok) {
                    alert('已添加到购物车');
                    this.loadCart();
                } else {
                    alert('添加失败: ' + data.error);
                }
            } catch (error) {
                console.error('Add to cart error:', error);
                alert('添加失败，请重试');
            }
        },
        async addToCartWithQuantity(productId) {
            if (!this.isLoggedIn) {
                alert('请先登录');
                this.showPage('login');
                return;
            }
            try {
                const response = await fetch(`${API_BASE}/cart`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${this.token}`
                    },
                    body: JSON.stringify({
                        product_id: productId,
                        quantity: this.quantity
                    })
                });
                const data = await response.json();
                if (response.ok) {
                    alert('已添加到购物车');
                    this.loadCart();
                } else {
                    alert('添加失败: ' + data.error);
                }
            } catch (error) {
                console.error('Add to cart error:', error);
                alert('添加失败，请重试');
            }
        },
        async loadCart() {
            if (!this.isLoggedIn) return;
            try {
                const response = await fetch(`${API_BASE}/cart`, {
                    headers: {
                        'Authorization': `Bearer ${this.token}`
                    }
                });
                const data = await response.json();
                if (response.ok) {
                    this.cartItems = data || [];
                    this.cartCount = this.cartItems.reduce((sum, item) => sum + item.quantity, 0);
                }
            } catch (error) {
                console.error('Load cart error:', error);
            }
        },
        async updateCartItem(itemId, quantity) {
            try {
                const response = await fetch(`${API_BASE}/cart/${itemId}`, {
                    method: 'PUT',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${this.token}`
                    },
                    body: JSON.stringify({ quantity: quantity })
                });
                if (response.ok) {
                    this.loadCart();
                }
            } catch (error) {
                console.error('Update cart error:', error);
            }
        },
        async removeFromCart(itemId) {
            try {
                const response = await fetch(`${API_BASE}/cart/${itemId}`, {
                    method: 'DELETE',
                    headers: {
                        'Authorization': `Bearer ${this.token}`
                    }
                });
                if (response.ok) {
                    this.loadCart();
                }
            } catch (error) {
                console.error('Remove from cart error:', error);
            }
        },
        async checkout() {
            if (this.cartItems.length === 0) {
                alert('购物车是空的');
                return;
            }
            // 这里应该先选择地址，简化处理直接使用第一个地址
            try {
                const addressResponse = await fetch(`${API_BASE}/addresses`, {
                    headers: {
                        'Authorization': `Bearer ${this.token}`
                    }
                });
                const addresses = await addressResponse.json();
                if (addresses.length === 0) {
                    alert('请先添加收货地址');
                    return;
                }
                const response = await fetch(`${API_BASE}/orders`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${this.token}`
                    },
                    body: JSON.stringify({
                        address_id: addresses[0].id
                    })
                });
                const data = await response.json();
                if (response.ok) {
                    alert('订单创建成功！');
                    this.loadCart();
                    this.loadOrders();
                    this.showPage('orders');
                } else {
                    alert('创建订单失败: ' + data.error);
                }
            } catch (error) {
                console.error('Checkout error:', error);
                alert('创建订单失败，请重试');
            }
        },
        async loadOrders() {
            if (!this.isLoggedIn) return;
            try {
                const response = await fetch(`${API_BASE}/orders`, {
                    headers: {
                        'Authorization': `Bearer ${this.token}`
                    }
                });
                const data = await response.json();
                if (response.ok) {
                    this.orders = data || [];
                }
            } catch (error) {
                console.error('Load orders error:', error);
            }
        },
        async payOrder(orderId) {
            try {
                // 创建支付
                const paymentResponse = await fetch(`${API_BASE}/payments`, {
                    method: 'POST',
                    headers: {
                        'Content-Type': 'application/json',
                        'Authorization': `Bearer ${this.token}`
                    },
                    body: JSON.stringify({
                        order_id: orderId,
                        payment_method: 'alipay'
                    })
                });
                const paymentData = await paymentResponse.json();
                if (paymentResponse.ok) {
                    // 确认支付（模拟）
                    const confirmResponse = await fetch(`${API_BASE}/payments/${paymentData.id}/confirm`, {
                        method: 'POST',
                        headers: {
                            'Authorization': `Bearer ${this.token}`
                        }
                    });
                    if (confirmResponse.ok) {
                        alert('支付成功！');
                        this.loadOrders();
                    } else {
                        alert('支付失败');
                    }
                } else {
                    alert('创建支付失败: ' + paymentData.error);
                }
            } catch (error) {
                console.error('Pay order error:', error);
                alert('支付失败，请重试');
            }
        },
        async cancelOrder(orderId) {
            if (!confirm('确定要取消这个订单吗？')) return;
            try {
                const response = await fetch(`${API_BASE}/orders/${orderId}/cancel`, {
                    method: 'PUT',
                    headers: {
                        'Authorization': `Bearer ${this.token}`
                    }
                });
                if (response.ok) {
                    alert('订单已取消');
                    this.loadOrders();
                } else {
                    const data = await response.json();
                    alert('取消订单失败: ' + data.error);
                }
            } catch (error) {
                console.error('Cancel order error:', error);
                alert('取消订单失败，请重试');
            }
        },
        getOrderStatus(status) {
            const statusMap = {
                0: '待支付',
                1: '待发货',
                2: '已发货',
                3: '已完成',
                4: '已取消'
            };
            return statusMap[status] || '未知';
        },
        formatDate(dateString) {
            const date = new Date(dateString);
            return date.toLocaleString('zh-CN');
        }
    }
}).mount('#app');

