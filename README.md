### 基于MySQL主键实现发号器

这⾥采⽤的是基于MySQL数据库主键做发号器的⽅案。
我们新建⼀个数据表，这个表结构简单，没有很多其他数据字段。
每有⼀次转链请求，我们都在这个数据表中插⼊⼀个新记录，那么我们可以使⽤该表的⾃增 ID 作为⽣成的号码。

* MySQL REPLACE
  `REPLACE` 的⼯作⽅式与 `INSERT `完全相同，只是如果表中的旧⾏与新⾏在 `PRIMARYKEY `或 `UNIQUE` 索引具有相同
  的值，则在插⼊新⾏之前删除旧⾏。
  这就让我们能够在数据库中的单⾏位置进⾏⾃动更新，并获得⼀个新的⾃动递增的主 ID





## 搭建项目框架

* 建库建表

1. 新建发号器表：

   ```sql
   CREATE TABLE `sequence` (
   `id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
   `stub` varchar(1) NOT NULL,
   `timestamp` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
   PRIMARY KEY (`id`),
   UNIQUE KEY `idx_uniq_stub` (`stub`)
   ) ENGINE=MyISAM DEFAULT CHARSET=utf8 COMMENT = '序号表';
   ```
2. 新建短链接-长链接映射表:

```sql
CREATE TABLE `sequence` (
`id` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
`stub` varchar(1) NOT NULL,
`timestamp` timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
PRIMARY KEY (`id`),
UNIQUE KEY `idx_uniq_stub` (`stub`)
) ENGINE=MyISAM DEFAULT CHARSET=utf8 COMMENT = '序号表';
```


* 编写go-zero框架的骨架

1. 编写api文件，用goctl生成代码

`goctl api go -api shortener.api -dir .`

2. 根据数据表生成model层代码

用datasource根据数据源的方式来生成./model的代码

`goctl model mysql datasource -url="root:123456@tcp(127.0.0.1:3307)/d1" -table="short_url_map" -dir="./model"`

3. 下载项目依赖

`go mod tidy`

4. 运行项目

`go run shortener.go`

5. 修改配置结构体和配置文件



## 编写单元测试
